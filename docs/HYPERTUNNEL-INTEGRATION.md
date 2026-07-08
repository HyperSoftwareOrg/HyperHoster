# HyperHoster × HyperTunnel — ingress integration (design note)

> Status: **future design**, not yet built. Captures the "make hosting easier/free
> for HyperTunnel subscribers" idea. The `pkg/tunnel` package is already shaped for
> this — see the `Transport` interface and the loopback stub.

## The problem this solves

To host a game server for friends, the server has to be **reachable from the
public internet**. On the target audience's networks (home NAT, school Wi-Fi,
CGNAT mobile) that normally means port-forwarding — which most can't or won't do,
and which school/CGNAT networks forbid outright. That friction is where players
give up.

HyperHoster already models the fix: `tunnel.Manager` opens a session that maps the
local game port (25565 Minecraft / 7777 Terraria) to a public edge address, so
players connect to `something.hyperhoster.com` with no port-forwarding. Today that
runs against a `loopbackTransport` stub. This note is how the **real** edge — the
HyperTunnel infrastructure — plugs in, and why bundling the two products makes each
more valuable.

## Why reuse HyperTunnel's infrastructure

From `../HyperTunnel/PLAN.md`:
- HyperTunnel already runs a **public-IP edge droplet in Sydney** (DigitalOcean,
  Marzban panel + Xray/VLESS+Reality), proven against real NSW school networks.
- Each customer is already a **Marzban user** (unique UUID + expiry) — an account
  system and billing relationship that exists today.
- Same **UBGHyper student funnel** feeds both products — the exact people who want
  to host Terraria/Minecraft for friends and are stuck behind NAT.

So we don't stand up new infra or a new account system — we add a **reverse-tunnel
relay** beside the existing Xray on the same edge node(s) and authenticate it with
the Marzban identity the customer already has.

## Technical shape

The VPN half of HyperTunnel is *outbound* (VLESS+Reality masquerading as HTTPS).
Hosting needs the opposite: *inbound* reverse tunneling. These coexist on the same
droplet:

```
players ──▶  au1.hyperhoster.com:PORT   (edge droplet, public IP)
                     │  reverse relay (frp / WireGuard / Xray-reverse)
                     ▼
            HyperHoster client  ──▶  127.0.0.1:7777  (local Terraria server)
```

1. **Edge relay**: run an `frps` (or WireGuard endpoint, or Xray reverse) on the
   HyperTunnel droplet, listening for outbound registrations from HyperHoster
   clients and exposing a public port per session.
2. **`HyperTunnelTransport`**: a `tunnel.Transport` implementation (drops in next to
   `transport_loopback.go`, `Manager` needs no changes). `Open()` dials the edge,
   registers `localPort → publicPort`, returns the public address; `Close()`
   deregisters.
3. **Auth = Marzban UUID**: the client presents the user's existing HyperTunnel
   subscription token. The edge checks it against Marzban (already the account DB)
   to authorise — and to pick the tier.
4. **Output**: a clean copyable string in the UI (already wired: `Session.PublicAddr`).
   Paid tiers get a **custom subdomain** — `yourname.hyperhoster.com`.

## The monetisation hook (the actual idea)

Tie the hosting ingress to the HyperTunnel subscription so each product sells the
other:

| Tier | Who | Ingress | Relay |
|---|---|---|---|
| **Ad-token** (exists) | no HyperTunnel sub | 2-hour tokens (watch-ad to extend), the current `pkg/tunnel` token model | shared relay, throttled |
| **HyperTunnel subscriber** | has any HyperTunnel plan | **hosting included free** — no tokens, no ad wall | their existing sub, better relay |
| **Premium** | subscriber + add-on | custom subdomain, dedicated low-latency relay | priority |

- The pitch flips: *"your school-Wi-Fi VPN also lets you host a Terraria server your
  mates can join — no port-forwarding, no tokens."* One subscription, two jobs.
- HyperHoster becomes a **second funnel into HyperTunnel**: free users hit the ad-token
  wall while hosting, and the upsell ("skip the ads — a HyperTunnel sub makes hosting
  free and adds a custom link") lands exactly when they're most engaged.
- Marginal cost stays tiny — same ~90%+ margin infra as the VPN (`PLAN.md §3`), and
  the soft data-cap approach there applies to relay bandwidth too.

## What already exists vs. what's needed

- ✅ `tunnel.Manager` + `Transport` interface + session model + server-authoritative
  token timer + 15-min warning + graceful close.
- ✅ Ad-token tier plumbing (`pkg/tunnel/token.go`).
- ⬜ `HyperTunnelTransport` (the reverse-relay client).
- ⬜ `frps`/WireGuard reverse relay on the HyperTunnel edge droplet.
- ⬜ Marzban-token check + tier lookup at the edge (extends the existing token API).
- ⬜ Custom-subdomain allocation for paid tiers.

## Open questions

- **Relay tech**: `frp` (simplest, TCP/UDP, per-session ports) vs WireGuard (lower
  overhead, needs key mgmt) vs Xray reverse (reuses the stack, more setup). `frp` is
  the fastest path to a working demo.
- **UDP**: Terraria/Minecraft are TCP, but some games/voice need UDP — confirm the
  relay handles it.
- **Latency**: Sydney edge is fine for AU; the US wave (`PLAN.md §7`) needs a US relay
  node, same as the VPN plan already calls for.
- **Abuse**: reverse tunnels can expose arbitrary local ports — restrict to the known
  game ports (25565/7777) and rate-limit per Marzban user.
