// Package tunnel manages the hyper-tunnel link that exposes a locally hosted
// game server to the public internet, bypassing carrier-grade NAT and
// restrictive networks. It binds a local loopback port (25565 for Minecraft,
// 7777 for Terraria) and forwards it to a HyperHoster edge node, surfacing a
// clean copyable address to the UI.
//
// This file defines the transport-agnostic session model and lifecycle. The
// concrete WireGuard / SSH-reverse-proxy backends and the server-side token
// accounting (see the monetisation blueprint) plug in through the Transport
// interface without changing callers.
package tunnel

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Game identifies the well-known local port a title listens on.
type Game string

const (
	Minecraft Game = "minecraft"
	Terraria  Game = "terraria"
)

// LocalPort returns the default loopback port for a game.
func (g Game) LocalPort() int {
	switch g {
	case Terraria:
		return 7777
	default:
		return 25565
	}
}

// Status is the lifecycle state of a tunnel session.
type Status string

const (
	StatusIdle       Status = "idle"
	StatusConnecting Status = "connecting"
	StatusActive     Status = "active"
	StatusClosing    Status = "closing"
	StatusClosed     Status = "closed"
	StatusError      Status = "error"
)

// Session is a live view of a tunnel, safe to serialise to the frontend.
type Session struct {
	ID         string    `json:"id"`
	Game       Game      `json:"game"`
	LocalPort  int       `json:"localPort"`
	PublicAddr string    `json:"publicAddr"` // e.g. "au1.hyperhoster.com:443"
	Status     Status    `json:"status"`
	StartedAt  time.Time `json:"startedAt"`
	// ExpiresAt is authoritative server-side time (ad-token tier). Zero means
	// no expiry (paid tier). The client never computes this locally.
	ExpiresAt time.Time `json:"expiresAt"`
}

// Remaining returns time left before expiry, or a negative duration once past.
// Zero ExpiresAt yields a very large duration (effectively unlimited).
func (s Session) Remaining(now time.Time) time.Duration {
	if s.ExpiresAt.IsZero() {
		return time.Duration(1<<62 - 1)
	}
	return s.ExpiresAt.Sub(now)
}

// Transport is the pluggable networking backend (WireGuard, SSH reverse proxy,
// …). Manager coordinates lifecycle; the transport does the actual forwarding.
type Transport interface {
	// Open establishes the forward and returns the public address assigned by
	// the edge node.
	Open(ctx context.Context, game Game, localPort int) (publicAddr string, err error)
	// Close tears down the forward. It must be idempotent.
	Close(ctx context.Context) error
	// Name identifies the transport for diagnostics/UI.
	Name() string
}

// Manager owns tunnel sessions and their lifecycle events.
type Manager struct {
	mu      sync.RWMutex
	newT    func() Transport
	session *Session
	trans   Transport
	// onEvent is invoked on every status change so the app layer can relay it
	// to the frontend via Wails events.
	onEvent func(Session)

	// --- token accounting + scheduling (ad-supported tier) ---------------
	tokens         TokenClient // nil => unmetered (paid/premium) session
	warnLead       time.Duration
	resyncInterval time.Duration
	onWarn         func(Session, time.Duration)
	onToken        func(Session, time.Duration)
	warnTimer      *time.Timer
	expireTimer    *time.Timer
	resyncStop     chan struct{}
	grant          TokenGrant
	grantAt        time.Time // local monotonic receipt time of the current grant
}

// New builds a Manager with a transport factory and an optional token client.
// A nil transport factory falls back to the dev loopback transport; a nil token
// client means sessions are unmetered (no expiry warning/closure).
func New(newTransport func() Transport, tokens TokenClient) *Manager {
	if newTransport == nil {
		newTransport = func() Transport { return &loopbackTransport{} }
	}
	return &Manager{
		newT:           newTransport,
		tokens:         tokens,
		warnLead:       DefaultWarningLead,
		resyncInterval: defaultResyncInterval,
		resyncStop:     make(chan struct{}),
	}
}

// OnEvent registers the status-change callback (wired to Wails runtime events).
func (m *Manager) OnEvent(fn func(Session)) {
	m.mu.Lock()
	m.onEvent = fn
	m.mu.Unlock()
}

// Current returns a snapshot of the active session, if any.
func (m *Manager) Current() *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.session == nil {
		return nil
	}
	cp := *m.session
	return &cp
}

// Open starts a tunnel for the given game on its default local port.
func (m *Manager) Open(ctx context.Context, id string, game Game) (*Session, error) {
	m.mu.Lock()
	if m.session != nil && m.session.Status == StatusActive {
		m.mu.Unlock()
		return nil, fmt.Errorf("tunnel: a session is already active")
	}
	trans := m.newT()
	sess := &Session{
		ID:        id,
		Game:      game,
		LocalPort: game.LocalPort(),
		Status:    StatusConnecting,
		StartedAt: time.Now(),
	}
	m.trans = trans
	m.session = sess
	m.mu.Unlock()
	m.emit(*sess)

	addr, err := trans.Open(ctx, game, sess.LocalPort)
	if err != nil {
		m.setStatus(StatusError)
		return nil, fmt.Errorf("tunnel: open via %s: %w", trans.Name(), err)
	}

	m.mu.Lock()
	m.session.PublicAddr = addr
	m.session.Status = StatusActive
	snapshot := *m.session
	m.mu.Unlock()
	m.emit(snapshot)

	// Arm token accounting: fetch the server-authoritative grant and schedule
	// the 15-minute warning + graceful expiry. No-op for unmetered sessions.
	m.startScheduling(ctx, id)
	return &snapshot, nil
}

// Close gracefully tears the active tunnel down. It never touches the local
// game-server process — severing the tunnel must not corrupt a live world.
func (m *Manager) Close(ctx context.Context) error {
	// Halt the warning/expiry timers first so a user-initiated close doesn't
	// leave a stray warning or double-close firing behind it.
	m.stopScheduling()

	m.mu.Lock()
	trans := m.trans
	if trans == nil || m.session == nil {
		m.mu.Unlock()
		return nil
	}
	m.session.Status = StatusClosing
	snap := *m.session
	m.mu.Unlock()
	m.emit(snap)

	err := trans.Close(ctx)

	m.mu.Lock()
	if m.session != nil {
		if err != nil {
			m.session.Status = StatusError
		} else {
			m.session.Status = StatusClosed
		}
		snap = *m.session
	}
	m.trans = nil
	m.mu.Unlock()
	m.emit(snap)
	return err
}

// SetExpiry records the server-authoritative expiry timestamp for the active
// session (set from the token API in the ad-supported tier).
func (m *Manager) SetExpiry(t time.Time) {
	m.mu.Lock()
	if m.session != nil {
		m.session.ExpiresAt = t
	}
	snap := m.snapshotLocked()
	m.mu.Unlock()
	if snap != nil {
		m.emit(*snap)
	}
}

func (m *Manager) setStatus(s Status) {
	m.mu.Lock()
	if m.session != nil {
		m.session.Status = s
	}
	snap := m.snapshotLocked()
	m.mu.Unlock()
	if snap != nil {
		m.emit(*snap)
	}
}

func (m *Manager) snapshotLocked() *Session {
	if m.session == nil {
		return nil
	}
	cp := *m.session
	return &cp
}

func (m *Manager) emit(s Session) {
	m.mu.RLock()
	fn := m.onEvent
	m.mu.RUnlock()
	if fn != nil {
		fn(s)
	}
}
