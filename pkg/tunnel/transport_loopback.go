package tunnel

import (
	"context"
	"fmt"
)

// loopbackTransport is the default, dependency-free transport used in
// development and tests. It performs no real forwarding — it simply reports a
// plausible public address so the full UI lifecycle can be exercised before the
// WireGuard / SSH edge backends are wired in (see the hyper-tunnel roadmap).
//
// Real transports live alongside this file (e.g. transport_wireguard.go) and
// satisfy the same Transport interface, so Manager needs no changes to adopt
// them.
type loopbackTransport struct {
	game Game
	port int
}

func (t *loopbackTransport) Open(_ context.Context, game Game, localPort int) (string, error) {
	t.game, t.port = game, localPort
	// Mirrors the edge-node egress model: local game port surfaced on 443 at a
	// regional node, under the hyperhoster.com apex.
	return fmt.Sprintf("au1.hyperhoster.com:443 -> 127.0.0.1:%d", localPort), nil
}

func (t *loopbackTransport) Close(_ context.Context) error { return nil }

func (t *loopbackTransport) Name() string { return "loopback (dev)" }
