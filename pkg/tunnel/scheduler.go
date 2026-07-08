package tunnel

import (
	"context"
	"time"
)

// DefaultWarningLead is how far ahead of expiry the in-game warning fires — the
// blueprint's "exactly 15 minutes before the tunnel closes".
const DefaultWarningLead = 15 * time.Minute

// defaultResyncInterval is how often the client re-validates the grant against
// the server, catching extensions (an ad was watched) or early revocation
// without waiting for the next timer.
const defaultResyncInterval = 60 * time.Second

// OnWarning registers the callback fired once, WarningLead before expiry. The
// app layer uses it to broadcast a console command into the running server and
// raise a desktop overlay.
func (m *Manager) OnWarning(fn func(sess Session, remaining time.Duration)) {
	m.mu.Lock()
	m.onWarn = fn
	m.mu.Unlock()
}

// OnToken registers a countdown callback fired on every (re)schedule and resync,
// so the UI can display live remaining time driven by server-authoritative data.
func (m *Manager) OnToken(fn func(sess Session, remaining time.Duration)) {
	m.mu.Lock()
	m.onToken = fn
	m.mu.Unlock()
}

// Remaining returns the server-authoritative time left on the active session,
// projected forward from the grant with the local monotonic clock. It never
// compares against the local wall clock, so a skewed system clock cannot buy
// extra time. Returns 0 when there is no active grant.
func (m *Manager) Remaining() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.remainingLocked()
}

func (m *Manager) remainingLocked() time.Duration {
	if !m.grant.Valid() || m.grantAt.IsZero() {
		return 0
	}
	left := m.grant.Window() - time.Since(m.grantAt)
	if left < 0 {
		return 0
	}
	return left
}

// startScheduling fetches the first grant for a session and arms the timers. A
// nil token client means an unmetered (paid/premium) session — no scheduling.
func (m *Manager) startScheduling(ctx context.Context, sessionID string) {
	m.mu.RLock()
	tokens := m.tokens
	m.mu.RUnlock()
	if tokens == nil {
		return
	}

	grant, err := tokens.Fetch(ctx, sessionID)
	if err != nil || !grant.Valid() {
		return // no valid time granted; caller keeps the tunnel unmetered/open
	}
	m.applyGrant(grant)
	go m.resyncLoop(sessionID)
}

// applyGrant stores a fresh grant and (re)arms the warning + expiry timers based
// purely on its server-side window.
func (m *Manager) applyGrant(grant TokenGrant) {
	lead := m.warnLead
	if lead <= 0 {
		lead = DefaultWarningLead
	}
	window := grant.Window()

	m.mu.Lock()
	m.grant = grant
	m.grantAt = time.Now()
	if m.session != nil {
		m.session.ExpiresAt = grant.ExpiresAt
	}
	m.stopTimersLocked()

	// Warning fires lead-before-expiry; if we're already inside the lead window
	// (e.g. a short top-up), fire it almost immediately.
	warnAfter := window - lead
	if warnAfter < 0 {
		warnAfter = 0
	}
	m.warnTimer = time.AfterFunc(warnAfter, m.fireWarning)
	m.expireTimer = time.AfterFunc(window, m.fireExpiry)

	snap := m.snapshotLocked()
	remaining := m.remainingLocked()
	onToken := m.onToken
	m.mu.Unlock()

	if snap != nil {
		m.emit(*snap)
		if onToken != nil {
			onToken(*snap, remaining)
		}
	}
}

// fireWarning runs lead-time before expiry: hand the session + remaining time to
// the warning callback. It does NOT close anything — closure is the expiry
// timer's job.
func (m *Manager) fireWarning() {
	m.mu.RLock()
	snap := m.snapshotLocked()
	remaining := m.remainingLocked()
	fn := m.onWarn
	m.mu.RUnlock()
	if snap != nil && fn != nil {
		fn(*snap, remaining)
	}
}

// fireExpiry runs at expiry: gracefully sever the tunnel. Per the blueprint this
// tears down routing only and never kills the local game-server process, so no
// world is corrupted.
func (m *Manager) fireExpiry() {
	m.stopScheduling()
	_ = m.Close(context.Background())
}

// resyncLoop periodically re-validates the grant with the server and reschedules
// if the authoritative expiry moved. This is the reconciliation half of the
// event-driven design: timers handle the common case, resync handles server-side
// changes the client didn't initiate.
func (m *Manager) resyncLoop(sessionID string) {
	m.mu.RLock()
	interval := m.resyncInterval
	tokens := m.tokens
	stop := m.resyncStop
	m.mu.RUnlock()
	if interval <= 0 {
		interval = defaultResyncInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			grant, err := tokens.Fetch(ctx, sessionID)
			cancel()
			if err != nil {
				continue // transient; keep the current schedule
			}
			if !grant.Valid() {
				m.fireExpiry() // server revoked the session
				return
			}
			m.mu.RLock()
			changed := !grant.ExpiresAt.Equal(m.grant.ExpiresAt)
			m.mu.RUnlock()
			if changed {
				m.applyGrant(grant)
			}
		}
	}
}

// Redeem exchanges a verified ad-completion token for more time and reschedules
// the warning/expiry timers off the new authoritative grant.
func (m *Manager) Redeem(ctx context.Context, adToken string) (TokenGrant, error) {
	m.mu.RLock()
	tokens := m.tokens
	var sessionID string
	if m.session != nil {
		sessionID = m.session.ID
	}
	m.mu.RUnlock()
	if tokens == nil {
		return TokenGrant{}, nil
	}
	grant, err := tokens.Redeem(ctx, sessionID, adToken)
	if err != nil {
		return TokenGrant{}, err
	}
	if grant.Valid() {
		m.applyGrant(grant)
	}
	return grant, nil
}

// stopScheduling halts the timers and the resync loop.
func (m *Manager) stopScheduling() {
	m.mu.Lock()
	m.stopTimersLocked()
	if m.resyncStop != nil {
		close(m.resyncStop)
		m.resyncStop = make(chan struct{})
	}
	m.mu.Unlock()
}

func (m *Manager) stopTimersLocked() {
	if m.warnTimer != nil {
		m.warnTimer.Stop()
		m.warnTimer = nil
	}
	if m.expireTimer != nil {
		m.expireTimer.Stop()
		m.expireTimer = nil
	}
}
