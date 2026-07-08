package tunnel

import (
	"context"
	"testing"
	"time"
)

// TestSchedulerWarningThenGracefulClose exercises the headline Prompt-3
// requirement on a compressed timeline: the warning must fire lead-time before
// expiry, and the tunnel must then close on its own. Uses the mock token client
// (server-authoritative window) so no network is involved.
func TestSchedulerWarningThenGracefulClose(t *testing.T) {
	m := New(nil, &MockTokenClient{Window: 300 * time.Millisecond})
	m.warnLead = 200 * time.Millisecond // warn ~100ms after open, expire ~300ms

	warned := make(chan time.Duration, 1)
	closed := make(chan struct{}, 1)
	m.OnWarning(func(_ Session, rem time.Duration) {
		select {
		case warned <- rem:
		default:
		}
	})
	m.OnEvent(func(s Session) {
		if s.Status == StatusClosed {
			select {
			case closed <- struct{}{}:
			default:
			}
		}
	})

	start := time.Now()
	if _, err := m.Open(context.Background(), "s1", Minecraft); err != nil {
		t.Fatalf("open: %v", err)
	}

	// Server-authoritative remaining should be populated right after open.
	if r := m.Remaining(); r <= 0 || r > 300*time.Millisecond {
		t.Fatalf("Remaining()=%v, want (0, 300ms]", r)
	}

	select {
	case <-warned:
		el := time.Since(start)
		if el < 50*time.Millisecond || el > 260*time.Millisecond {
			t.Fatalf("warning fired at %v, want ~100ms (before the 300ms expiry)", el)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("warning never fired")
	}

	select {
	case <-closed:
		if el := time.Since(start); el < 250*time.Millisecond {
			t.Fatalf("tunnel closed at %v, earlier than the 300ms expiry", el)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("tunnel never closed after expiry")
	}
}

// TestRedeemReschedules proves an ad-redeem extends the window off a fresh
// server grant rather than local time.
func TestRedeemReschedules(t *testing.T) {
	m := New(nil, &MockTokenClient{Window: 5 * time.Second})
	if _, err := m.Open(context.Background(), "s2", Minecraft); err != nil {
		t.Fatalf("open: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	before := m.Remaining()
	if _, err := m.Redeem(context.Background(), "ad-token"); err != nil {
		t.Fatalf("redeem: %v", err)
	}
	after := m.Remaining()
	if after <= before {
		t.Fatalf("redeem did not extend: before=%v after=%v", before, after)
	}
	_ = m.Close(context.Background())
}
