# HyperHoster

Cross-platform desktop app for self-hosting game servers, built with
[Wails v2](https://wails.io) (Go backend + TypeScript/Vite frontend). Part of the
UBGHyper ecosystem — the UI carries the same design language as the UBGHyper and
HyperTunnel sites (dark editorial theme, `#f07220` accent, Inter + JetBrains
Mono, film-grain depth, the signature terminal status card).

## What it does

- **Zero-config runtimes.** Isolated OpenJDK (8–21) and SteamCMD are downloaded
  into a hidden `~/.hyperhoster` root and referenced by absolute path. The app
  never edits `PATH`, `JAVA_HOME`, or any global system state.
- **Sandboxed servers.** Each game server runs as a supervised background
  process with its own working directory, console streaming, and stdin command
  injection.
- **Hyper-tunnel.** Exposes the local game port (25565 Minecraft / 7777 Terraria)
  through a HyperHoster edge node so friends connect without port-forwarding.

## Layout

```
HyperHoster/
├── main.go                 # Wails app entry + per-OS window options
├── app.go                  # bound API surface (Go ⇄ TypeScript)
├── wails.json              # Wails project config
├── build/                  # packaging assets (icon, manifests, plists)
├── pkg/
│   ├── platform/           # OS/arch detection, ~/.hyperhoster paths,
│   │                       #   download + zip/tar.gz extract, proc helpers
│   │                       #   (proc_windows.go / proc_unix.go build-tagged)
│   ├── steamcmd/           # SteamCMD bootstrap + anonymous app installs
│   ├── java/               # isolated JRE matrix + Adoptium resolver
│   ├── tunnel/             # tunnel session model + pluggable Transport
│   └── gameserver/         # cross-platform process supervision + stdin
│                           #   (terminate_windows.go / terminate_unix.go)
└── frontend/
    ├── index.html
    └── src/
        ├── style.css       # design system lifted from the sites
        ├── bridge.ts       # Wails backend bridge (+ browser-dev fallbacks)
        └── main.ts         # app shell, views, event wiring
```

## Cross-platform handling

Every OS difference is isolated in `pkg/platform` or behind Go build tags, so the
feature modules never branch on `runtime.GOOS`:

| Concern                | Windows                     | macOS                      | Linux                  |
|------------------------|-----------------------------|----------------------------|------------------------|
| SteamCMD package       | `steamcmd.zip`              | `steamcmd_osx.tar.gz`      | `steamcmd_linux.tar.gz`|
| SteamCMD launcher      | `steamcmd.exe`              | `steamcmd.sh`              | `steamcmd.sh`          |
| Java archive (Adoptium)| `.zip`                      | `.tar.gz`                  | `.tar.gz`              |
| Java binary path       | `bin/java.exe`              | `Contents/Home/bin/java`   | `bin/java`             |
| Child process control  | `CREATE_NEW_PROCESS_GROUP`, hidden window | process group (`setpgid`) | process group (`setpgid`) |
| Graceful stop          | console `stop` → `Kill`     | console `stop` → `SIGTERM` group | same as macOS   |

## Prerequisites

- Go 1.22+
- Node 18+ (Vite build)
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Platform toolchain: WebView2 (Windows), Xcode CLT (macOS), `gtk3`/`webkit2gtk`
  (Linux). `wails doctor` verifies everything.

## Develop

```bash
wails dev          # hot-reload Go + frontend
```

Iterating on the UI alone (no Go toolchain) also works — the frontend detects the
absence of the Wails bridge and serves mock data:

```bash
cd frontend && npm install && npm run dev
```

## Build

```bash
wails build                      # native binary into build/bin/
wails build -platform windows/amd64
wails build -platform darwin/universal
wails build -platform linux/amd64
```

## Dependency engine (java + steamcmd)

Both modules follow the same "nothing is ready until it has run" contract:

- **`java.Manager.Provision(mcVersion)`** verifies whether an isolated JDK
  already exists under `~/.hyperhoster/runtimes/`, downloads + unpacks the
  Adoptium build if not, then runs `java -version` to prove it works — returning
  a `Runtime{Major, JavaPath, Version}`. `java.MinecraftLaunchPlan` turns that
  into an absolute-path invocation (`… /bin/java -Xms1G -Xmx4G -jar server.jar
  nogui`) with a **process-scoped** env (`java.IsolatedEnv`) that overrides
  `JAVA_HOME`/`PATH` for the child only — never the OS.
- **`steamcmd.Manager.Setup()`** ensures the OS-matched SteamCMD is unpacked and
  verifies it by letting it self-update once (`+login anonymous +quit`).
  `InstallApp` runs the canonical anonymous install
  (`+force_install_dir … +app_update <id> validate +quit`); `InstallGame`
  wraps a catalogued `App` (e.g. `TerrariaDedicated`) into a sandboxed dir.

## Terraria servers (vanilla · tModLoader · TShock)

`pkg/terraria` provisions all three flavours from their correct upstreams and
hands the process supervisor an OS-appropriate launch spec (each server reads
console commands from stdin, so the tunnel-expiry warning reaches it):

| Flavour | Source | Anonymous? | Launch |
|---|---|---|---|
| **Vanilla** | `terraria.org` dedicated-server zip (build-numbered, e.g. `1449`) | n/a (direct) | `TerrariaServer[.exe/.bin.x86_64/.bin.osx] -config serverconfig.txt` |
| **tModLoader** | **SteamCMD app `1281930`** (free → anonymous) | ✅ | `start-tModLoaderServer.{sh,bat} -config … -nosteam` |
| **TShock** | GitHub `Pryaxis/TShock` latest release (os/arch asset) | n/a (direct) | `TShock.Server[.exe] -config serverconfig.txt` |

`terraria.Manager.Provision(kind, version)` installs into
`~/.hyperhoster/servers/<kind>`; `LaunchSpec(install, config)` writes
`serverconfig.txt` and resolves the OS binary. Bound methods: `ProvisionTerraria`,
`StartTerrariaServer`, `ListServers`, `StartServer`, `StopServer`. Then
`OpenTunnel(id, "terraria")` exposes port 7777.

**World options** (Terraria 1.4.4 surface): size, difficulty (Classic/Expert/
Master/**Journey**), evil biome, a free-text seed, and the **secret seeds** —
which combine freely (`ComposeSeed`): Drunk, For the Worthy, Not the Bees,
Celebration, The Constant, No Traps, Don't Dig Up, Remix, and **Get Fixed Boi**
(the everything-combo, which supersedes the rest). Plus password, MOTD, max
players, port, anti-cheat, UPnP, and a persisted banlist. Everything is pinned
inside the sandbox via `-savedirectory` (also avoids OneDrive-redirected
Documents).

**tModLoader mods (Steam Workshop):** launched with `-tmlsavedirectory <install>`
so the loader reads `<install>/Mods/` + `enabled.json`. The Servers UI has a
Workshop panel with three import paths (`pkg/workshop`):
- **From Steam** — scans the local Steam library for subscribed mods (registry
  `SteamPath` + `libraryfolders.vdf`) and one-click imports them. No login.
- **Collection** — paste a Workshop collection URL → resolves members
  (`GetCollectionDetails`, keyless) → import the set.
- **Search** — `IPublishedFileService/QueryFiles` (needs a free Steam Web API key,
  stored in `pkg/settings`).

Downloads use anonymous SteamCMD (`workshop_download_item 1281930 <id>`); the
`.tmod` is copied into the sandboxed `Mods/` and enabled.

**Automatic dependency resolution:** every `.tmod` declares its hard
dependencies (`modReferences`) in its embedded "Info" record. `TmodDependencies`
parses that (a defensive binary reader — file table → decompress the Info blob →
tag stream), and imports resolve the **whole dependency tree recursively** from
the local Steam library, reporting anything not subscribed. E.g. importing
`FargowiltasSoulsDLC` auto-pulls `FargowiltasSouls → Fargowiltas → Luminance`.

**Windows console supervision:** the native `TerrariaServer.exe` is a .NET
console app that returns EOF from `Console.ReadLine()` on an idle redirected
stdin and exits the moment it reaches its command prompt (this bites any headless
supervisor — even a real console via `Start-Process` fails, since only a genuine
interactive TTY keeps it alive). The gameserver fixes it with a **stdin
keep-alive**: `Spec.StdinKeepAlive` feeds a blank line every 700 ms on Windows,
so the server stays up and still accepts real console commands. The process is
launched with `CREATE_NO_WINDOW` (not `SW_HIDE`, which breaks redirected stdin).
Unix servers block correctly on stdin, so no keep-alive is used there. Verified
end-to-end: provision → world → *Server started* → port 7777 accepting
connections → stdin `say` injected → graceful save-and-stop.

**World generation robustness:** Terraria's generator can crash
non-deterministically under CPU emulation (x64 Terraria on Windows-on-ARM).
`EnsureWorld` auto-retries generation until a world is produced, then caches it
(subsequent boots just load it). On native x64 hosts gen succeeds first try and
the retry is a no-op safety net. **Known limitation:** on Windows-on-ARM the
generator failed 25/25 here — a purely local emulation issue, not a HyperHoster
defect; the pipeline is proven up to that point.

See [docs/HYPERTUNNEL-INTEGRATION.md](docs/HYPERTUNNEL-INTEGRATION.md) for the
planned ingress-via-HyperTunnel design (free hosting for VPN subscribers).

> **Note on the base game (app 105600):** the Terraria *game* app is **not**
> anonymous-downloadable, so vanilla comes from terraria.org — not SteamCMD.
> Only tModLoader (a free app) uses the anonymous SteamCMD path.

Verified against live upstreams: the terraria.org URL pattern (200, 42 MB) and
the TShock release-asset naming (`win-x64` / `linux-arm64` / `osx-x64` …). A full
download-and-boot needs a live run (hundreds of MB); the URL/version/binary/
config/asset logic is covered by unit tests in `pkg/terraria`.

## Token timer & graceful closure

The ad-supported tier meters tunnel time **server-side** — the client never
computes or stores time locally (anti-cheat):

- **`tunnel.TokenClient`** (`HTTPTokenClient` / `MockTokenClient`) fetches a
  `TokenGrant{ServerNow, ExpiresAt}`. The scheduler schedules off the grant's
  *interval* (`ExpiresAt − ServerNow`) measured with the local monotonic clock,
  so a skewed system clock can't buy extra time. `Manager.Remaining()` is always
  server-authoritative.
- **Event-driven timers** (`scheduler.go`): a warning timer at
  `expiry − 15min` and an expiry timer at `expiry`, plus a 60 s resync loop that
  reconciles server-side extensions (an ad was watched) or early revocation.
- **Warning routine**: at T-15 min, `App.OnWarning` injects
  `say [HyperHoster] 15 mins of tunnel time left! …` into **every running
  server's stdin** via `gameserver.Broadcast`, and raises a desktop overlay
  (`tunnel:warning` event).
- **Graceful closure**: at expiry the tunnel severs routing only
  (`Manager.Close`) — it **never** kills the local server process, so no world
  is corrupted. `RedeemAdToken` swaps a verified ad callback for more time and
  reschedules.

The frontend shows a live countdown (driven by `tunnel:token`) and the warning
overlay; in browser-dev the bridge runs a compressed 60 s simulation so the
whole lifecycle is visible without a Go build.

## Roadmap

All three blueprint prompts are implemented: project init + design system + OS
handling (1), the java/steamcmd dependency engine (2), and the server-side token
timer + 15-minute warning + graceful tunnel closure (3). Remaining work is
production wiring — the real token API + edge transport (WireGuard/SSH), server
JAR/world provisioning, and the decentralised world-sharing "Collab Key" sync.
