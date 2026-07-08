package tunnel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TokenGrant is the server-authoritative accounting for a tunnel session. Both
// timestamps come from the remote API — the client never invents them. The
// anti-cheat rule from the blueprint: time tokens are validated entirely
// server-side and are never read from or written to local config files.
type TokenGrant struct {
	SessionID string    `json:"sessionId"`
	ServerNow time.Time `json:"serverNow"` // authoritative "now" on the server
	ExpiresAt time.Time `json:"expiresAt"` // authoritative expiry
}

// Valid reports whether the grant describes live, unexpired time. Comparison is
// done purely between the two server timestamps, so a wrong local clock cannot
// make an expired session look valid (or vice-versa).
func (g TokenGrant) Valid() bool {
	return !g.ExpiresAt.IsZero() && g.ExpiresAt.After(g.ServerNow)
}

// Window is the server-side remaining duration at the instant the grant was
// issued (ExpiresAt − ServerNow). The scheduler measures this interval forward
// with the local monotonic clock — never by comparing to a local wall time.
func (g TokenGrant) Window() time.Duration {
	if !g.Valid() {
		return 0
	}
	return g.ExpiresAt.Sub(g.ServerNow)
}

// TokenClient is the boundary to the remote token API. Implementations must
// return server-supplied timestamps; they must not synthesise time locally.
type TokenClient interface {
	// Fetch returns the current authoritative grant for a session.
	Fetch(ctx context.Context, sessionID string) (TokenGrant, error)
	// Redeem exchanges a verified ad-completion callback token for extended
	// time and returns the new authoritative grant.
	Redeem(ctx context.Context, sessionID, adToken string) (TokenGrant, error)
}

// --- HTTP implementation ---------------------------------------------------

// HTTPTokenClient talks to the HyperHoster token API. The server owns all time
// arithmetic (ExpirationTime = CurrentTime + 2h on a valid ad callback); this
// client only transports grants.
type HTTPTokenClient struct {
	BaseURL string
	client  *http.Client
}

// NewHTTPTokenClient builds a client against baseURL (e.g. "https://api.hyperhoster.com").
func NewHTTPTokenClient(baseURL string) *HTTPTokenClient {
	return &HTTPTokenClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *HTTPTokenClient) Fetch(ctx context.Context, sessionID string) (TokenGrant, error) {
	u := fmt.Sprintf("%s/v1/session/%s/token", c.BaseURL, url.PathEscape(sessionID))
	return c.get(ctx, u)
}

func (c *HTTPTokenClient) Redeem(ctx context.Context, sessionID, adToken string) (TokenGrant, error) {
	u := fmt.Sprintf("%s/v1/session/%s/redeem?ad=%s", c.BaseURL, url.PathEscape(sessionID), url.QueryEscape(adToken))
	return c.get(ctx, u)
}

func (c *HTTPTokenClient) get(ctx context.Context, u string) (TokenGrant, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return TokenGrant{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return TokenGrant{}, fmt.Errorf("token API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return TokenGrant{}, fmt.Errorf("token API returned %s", resp.Status)
	}
	var g TokenGrant
	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil {
		return TokenGrant{}, fmt.Errorf("decode token grant: %w", err)
	}
	if g.ServerNow.IsZero() {
		return TokenGrant{}, fmt.Errorf("token API omitted serverNow — refusing to trust local time")
	}
	return g, nil
}

// --- Mock implementation (dev / offline) -----------------------------------

// MockTokenClient stands in for the remote API during development. It still
// models the server-authoritative shape: it returns a ServerNow and grants a
// fixed window, and Redeem extends from that ServerNow — so the scheduler code
// path is identical to production.
type MockTokenClient struct {
	// Window is the granted duration (default 2h to match the ad tier).
	Window time.Duration
	// now lets tests inject a clock; nil uses time.Now.
	now func() time.Time
}

func (m *MockTokenClient) serverNow() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func (m *MockTokenClient) window() time.Duration {
	if m.Window <= 0 {
		return 2 * time.Hour
	}
	return m.Window
}

func (m *MockTokenClient) grant(sessionID string) TokenGrant {
	now := m.serverNow()
	return TokenGrant{SessionID: sessionID, ServerNow: now, ExpiresAt: now.Add(m.window())}
}

func (m *MockTokenClient) Fetch(_ context.Context, sessionID string) (TokenGrant, error) {
	return m.grant(sessionID), nil
}

func (m *MockTokenClient) Redeem(_ context.Context, sessionID, _ string) (TokenGrant, error) {
	return m.grant(sessionID), nil
}
