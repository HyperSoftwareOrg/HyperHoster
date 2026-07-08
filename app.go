package main

import (
	"context"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"hyperhoster/pkg/gameserver"
	"hyperhoster/pkg/java"
	"hyperhoster/pkg/platform"
	"hyperhoster/pkg/settings"
	"hyperhoster/pkg/steamcmd"
	"hyperhoster/pkg/terraria"
	"hyperhoster/pkg/tunnel"
	"hyperhoster/pkg/workshop"
)

// App is the single struct bound to the Wails frontend. It owns the four core
// managers and translates their events into Wails runtime events the UI listens
// for. Method names on App become callable from TypeScript.
type App struct {
	ctx context.Context

	java     *java.Manager
	steam    *steamcmd.Manager
	terraria *terraria.Manager
	tunnel   *tunnel.Manager
	servers  *gameserver.Manager
	workshop *workshop.Client
}

// warningCommand is injected into every running server's console 15 minutes
// before the tunnel closes (blueprint verbatim).
const warningCommand = "say [HyperHoster] 15 mins of tunnel time left! Watch an ad now to keep playing!"

// tokenAPIBase is the remote token API. In dev builds it is empty, which selects
// the mock client so the full timer path runs offline.
const tokenAPIBase = ""

// newTokenClient chooses the real HTTP client when an API base is configured,
// otherwise the mock (which still models server-authoritative timestamps).
func newTokenClient() tunnel.TokenClient {
	if tokenAPIBase != "" {
		return tunnel.NewHTTPTokenClient(tokenAPIBase)
	}
	return &tunnel.MockTokenClient{}
}

// NewApp constructs the App and its managers. Managers that only touch disk
// lazily (java, tunnel, gameserver) are created eagerly; steamcmd is resolved on
// startup because it needs the hidden root to exist.
func NewApp() *App {
	return &App{
		java:     java.New(),
		tunnel:   tunnel.New(nil, newTokenClient()),
		servers:  gameserver.New(),
		workshop: workshop.New(),
	}
}

// startup runs once the Wails runtime is ready. We stash the context (needed to
// emit events) and fan every manager's callbacks out to the frontend.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	if sm, err := steamcmd.New(); err == nil {
		a.steam = sm
	}
	// Terraria provisioner composes SteamCMD (for tModLoader); vanilla/TShock
	// work even if steam is nil.
	a.terraria = terraria.New(a.steam)

	a.tunnel.OnEvent(func(s tunnel.Session) {
		runtime.EventsEmit(ctx, "tunnel:status", s)
	})
	// Live countdown updates (server-authoritative remaining time).
	a.tunnel.OnToken(func(s tunnel.Session, remaining time.Duration) {
		runtime.EventsEmit(ctx, "tunnel:token", map[string]interface{}{
			"session":          s,
			"remainingSeconds": int(remaining.Seconds()),
		})
	})
	// The warning routine: fires exactly 15 minutes before closure. It injects
	// the alert into every running server's console AND raises a desktop overlay.
	a.tunnel.OnWarning(func(s tunnel.Session, remaining time.Duration) {
		sent := a.servers.Broadcast(warningCommand)
		runtime.EventsEmit(ctx, "tunnel:warning", map[string]interface{}{
			"session":          s,
			"remainingSeconds": int(remaining.Seconds()),
			"command":          warningCommand,
			"serversNotified":  sent,
		})
	})
	a.servers.OnLog(func(id, line string) {
		runtime.EventsEmit(ctx, "server:log", map[string]string{"id": id, "line": line})
	})
	a.servers.OnStatus(func(id string, s gameserver.Status) {
		runtime.EventsEmit(ctx, "server:status", map[string]string{"id": id, "status": string(s)})
	})
}

// shutdown gracefully stops every running server so no world is corrupted when
// the app closes — the tunnel severing rule from the blueprint applies here too.
func (a *App) shutdown(ctx context.Context) {
	a.servers.StopAll(10 * time.Second)
	_ = a.tunnel.Close(ctx)
}

// --- Frontend-facing API ---------------------------------------------------

// SystemInfo is the environment snapshot the UI shows in its status card.
type SystemInfo struct {
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	Supported     bool   `json:"supported"`
	HomeDir       string `json:"homeDir"`
	SteamCMDReady bool   `json:"steamCmdReady"`
}

// GetSystemInfo reports the host platform and install state to the frontend.
func (a *App) GetSystemInfo() SystemInfo {
	home, _ := platform.HomeDir()
	info := SystemInfo{
		OS:        string(platform.Current()),
		Arch:      string(platform.CurrentArch()),
		Supported: platform.Supported(),
		HomeDir:   home,
	}
	if a.steam != nil {
		info.SteamCMDReady = a.steam.Installed()
	}
	return info
}

// ProvisionJava downloads (if needed), unpacks, and *verifies* an isolated JDK
// for the given Minecraft version, returning the resolved runtime (major
// version, absolute java path, and the version string the binary reported). No
// global environment is touched.
func (a *App) ProvisionJava(mcVersion string) (java.Runtime, error) {
	return a.java.ProvisionForMinecraft(a.ctx, mcVersion)
}

// EnsureJavaForMinecraft returns just the absolute java binary path — kept for
// callers that don't need the full verified runtime.
func (a *App) EnsureJavaForMinecraft(mcVersion string) (string, error) {
	return a.java.EnsureForMinecraft(a.ctx, mcVersion)
}

// EnsureSteamCMD runs the full SteamCMD setup: install the OS-matched binary and
// verify it by letting it self-update once.
func (a *App) EnsureSteamCMD() error {
	if a.steam == nil {
		sm, err := steamcmd.New()
		if err != nil {
			return err
		}
		a.steam = sm
	}
	return a.steam.Setup(a.ctx, nil)
}

// StartMinecraftServer provisions the correct isolated runtime for mcVersion,
// builds the absolute-path launch plan, and starts the jar as a sandboxed
// background process. serverDir must already contain serverJar (provisioned
// separately). This is the end-to-end wiring of the dependency engine into the
// process supervisor.
func (a *App) StartMinecraftServer(id, name, mcVersion, serverDir, serverJar string, minMB, maxMB int) error {
	rt, err := a.java.ProvisionForMinecraft(a.ctx, mcVersion)
	if err != nil {
		return err
	}
	plan := java.MinecraftLaunchPlan(rt, serverDir, serverJar, java.MemoryOpts{MinMB: minMB, MaxMB: maxMB})
	_, err = a.servers.Start(gameserver.Spec{
		ID:          id,
		Name:        name,
		Command:     plan.Command,
		Args:        plan.Args,
		WorkDir:     plan.WorkDir,
		Env:         plan.Env,
		StopCommand: "stop", // Minecraft's console shutdown command
	})
	return err
}

// ProvisionTerraria downloads/installs a Terraria server flavour (vanilla,
// tmodloader, tshock). version applies to vanilla/tshock; tModLoader ignores it
// (SteamCMD pulls the latest validated build).
func (a *App) ProvisionTerraria(kind, version string) (terraria.ServerInstall, error) {
	return a.terraria.Provision(a.ctx, terraria.Kind(kind), version, nil)
}

// StartTerrariaServer provisions (if needed), writes serverconfig.txt, and
// starts the server as a supervised background process. Returns the install so
// the UI can then open a tunnel on port 7777.
func (a *App) StartTerrariaServer(kind, version string, cfg terraria.Config) (terraria.ServerInstall, error) {
	inst, err := a.terraria.Provision(a.ctx, terraria.Kind(kind), version, nil)
	if err != nil {
		return terraria.ServerInstall{}, err
	}
	// For tModLoader, merge any manually-listed mods into enabled.json without
	// clobbering mods already imported from the Workshop.
	if terraria.Kind(kind) == terraria.TModLoader && len(cfg.Mods) > 0 {
		if err := a.terraria.AddEnabledMods(inst, cfg.Mods); err != nil {
			return terraria.ServerInstall{}, err
		}
	}
	// Generate the world up front, auto-retrying transient generator crashes,
	// streaming progress into the server console. No-op if it already exists.
	onLog := func(line string) {
		runtime.EventsEmit(a.ctx, "server:log", map[string]string{"id": kind, "line": line})
	}
	if err := a.terraria.EnsureWorld(a.ctx, inst, cfg, 12, onLog); err != nil {
		return terraria.ServerInstall{}, err
	}
	// The world now exists; the real launch loads it (fast, no regeneration).
	spec, err := a.terraria.LaunchSpecFromInstall(inst)
	if err != nil {
		return terraria.ServerInstall{}, err
	}
	if _, err := a.servers.Start(spec); err != nil {
		return terraria.ServerInstall{}, err
	}
	return inst, nil
}

// ServerInfo is a summary of a provisioned server for the UI list.
type ServerInfo struct {
	Kind    string `json:"kind"`
	Dir     string `json:"dir"`
	Version string `json:"version"`
	Status  string `json:"status"` // running | stopped
}

// ListServers reports every Terraria flavour already installed under the
// sandbox, merged with live running state — so the UI shows them across restarts.
func (a *App) ListServers() []ServerInfo {
	states := a.servers.States()
	out := []ServerInfo{}
	for _, inst := range a.terraria.DetectInstalled() {
		status := "stopped"
		if s, ok := states[string(inst.Kind)]; ok && s == gameserver.StatusRunning {
			status = "running"
		}
		out = append(out, ServerInfo{Kind: string(inst.Kind), Dir: inst.Dir, Version: inst.Version, Status: status})
	}
	return out
}

// StartServer relaunches an already-installed server, reusing its saved config
// (no re-download, no world regeneration).
func (a *App) StartServer(kind string) error {
	for _, inst := range a.terraria.DetectInstalled() {
		if string(inst.Kind) == kind {
			spec, err := a.terraria.LaunchSpecFromInstall(inst)
			if err != nil {
				return err
			}
			_, err = a.servers.Start(spec)
			return err
		}
	}
	return fmt.Errorf("server %q is not installed", kind)
}

// StopServer gracefully stops a running server by id (the Terraria kind).
func (a *App) StopServer(id string) error {
	return a.servers.Stop(id, 10*time.Second)
}

// OpenSandbox reveals the ~/.hyperhoster root in the OS file explorer.
func (a *App) OpenSandbox() error {
	dir, err := platform.SubDir()
	if err != nil {
		return err
	}
	return platform.OpenPath(dir)
}

// OpenModsFolder reveals the tModLoader Mods folder (creating it) so the user
// can drop .tmod files in. Returns the path for display.
func (a *App) OpenModsFolder() (string, error) {
	mods, err := platform.ServersDir("tmodloader", "Mods")
	if err != nil {
		return "", err
	}
	return mods, platform.OpenPath(mods)
}

// SecretSeeds lists the recognised special-world keys for the UI.
func (a *App) SecretSeeds() []string {
	return terraria.SecretSeedKeys()
}

// --- Workshop mods (tModLoader) --------------------------------------------

// LocalModInfo is a subscribed Workshop mod found in the user's local Steam.
type LocalModInfo struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	InternalName string `json:"internalName"`
	TmodPath     string `json:"tmodPath"`
	Size         int64  `json:"size"`
	SizeText     string `json:"sizeText"`
}

// ResolveWorkshopCollection turns a Workshop collection URL/id into its member
// mods with metadata — the "import a modpack" path.
func (a *App) ResolveWorkshopCollection(urlOrID string) ([]workshop.Item, error) {
	id := workshop.ParseID(urlOrID)
	if id == "" {
		return nil, fmt.Errorf("couldn't read a Workshop id from %q", urlOrID)
	}
	childIDs, err := a.workshop.Collection(a.ctx, id)
	if err != nil {
		return nil, err
	}
	return a.workshop.Details(a.ctx, childIDs...)
}

// LookupWorkshopItem fetches metadata for a single Workshop URL/id (preview).
func (a *App) LookupWorkshopItem(urlOrID string) (workshop.Item, error) {
	id := workshop.ParseID(urlOrID)
	if id == "" {
		return workshop.Item{}, fmt.Errorf("couldn't read a Workshop id from %q", urlOrID)
	}
	items, err := a.workshop.Details(a.ctx, id)
	if err != nil {
		return workshop.Item{}, err
	}
	if len(items) == 0 {
		return workshop.Item{}, fmt.Errorf("Workshop item %s not found", id)
	}
	return items[0], nil
}

// SearchWorkshop searches tModLoader mods by text (needs the stored Steam key).
func (a *App) SearchWorkshop(query string) ([]workshop.Item, error) {
	key := settings.Load().SteamAPIKey
	return a.workshop.Search(a.ctx, key, query, 20)
}

// ScanLocalMods lists tModLoader mods already subscribed in the local Steam
// install, enriched with titles/sizes from the Workshop API.
func (a *App) ScanLocalMods() ([]LocalModInfo, error) {
	local := workshop.ScanLocal()
	out := make([]LocalModInfo, 0, len(local))
	ids := make([]string, 0, len(local))
	for _, m := range local {
		ids = append(ids, m.ID)
	}
	byID := map[string]workshop.Item{}
	if items, err := a.workshop.Details(a.ctx, ids...); err == nil {
		for _, it := range items {
			byID[it.ID] = it
		}
	}
	for _, m := range local {
		info := LocalModInfo{ID: m.ID, Title: m.InternalName, InternalName: m.InternalName, TmodPath: m.TmodPath}
		if it, ok := byID[m.ID]; ok {
			info.Title = it.Title
			info.Size = it.FileSize
			info.SizeText = workshop.HumanSize(it.FileSize)
		}
		out = append(out, info)
	}
	return out, nil
}

// ImportWorkshopMods downloads Workshop mods (by id) via SteamCMD, installs them
// into the tModLoader server, auto-resolves dependencies, and enables everything
// — streaming progress to the UI.
func (a *App) ImportWorkshopMods(kind string, ids []string) (terraria.ImportResult, error) {
	inst, err := a.terrariaInstall(kind)
	if err != nil {
		return terraria.ImportResult{}, err
	}
	onLog := func(line string) { runtime.EventsEmit(a.ctx, "server:log", map[string]string{"id": kind, "line": line}) }
	return a.terraria.ImportWorkshopMods(a.ctx, inst, ids, onLog)
}

// ImportLocalMods copies subscribed .tmod files from local Steam into the server,
// auto-resolving dependencies from the local library.
func (a *App) ImportLocalMods(kind string, tmodPaths []string) (terraria.ImportResult, error) {
	inst, err := a.terrariaInstall(kind)
	if err != nil {
		return terraria.ImportResult{}, err
	}
	onLog := func(line string) { runtime.EventsEmit(a.ctx, "server:log", map[string]string{"id": kind, "line": line}) }
	return a.terraria.ImportLocalTmods(inst, tmodPaths, onLog)
}

// GetEnabledMods returns the server's currently enabled mod internal names.
func (a *App) GetEnabledMods(kind string) []string {
	inst, err := a.terrariaInstall(kind)
	if err != nil {
		return []string{}
	}
	return a.terraria.EnabledMods(inst)
}

// RemoveEnabledMod disables a mod (drops it from enabled.json; the .tmod stays).
func (a *App) RemoveEnabledMod(kind, name string) error {
	inst, err := a.terrariaInstall(kind)
	if err != nil {
		return err
	}
	kept := []string{}
	for _, m := range a.terraria.EnabledMods(inst) {
		if m != name {
			kept = append(kept, m)
		}
	}
	return terraria.WriteEnabledMods(inst, kept)
}

// terrariaInstall resolves an installed server for mod operations, provisioning
// the tModLoader base if it isn't present yet.
func (a *App) terrariaInstall(kind string) (terraria.ServerInstall, error) {
	for _, inst := range a.terraria.DetectInstalled() {
		if string(inst.Kind) == kind {
			return inst, nil
		}
	}
	// Not installed yet — return a path-only reference so mod operations (which
	// only need the Mods folder) never trigger a full base download. The base is
	// installed when the server is actually provisioned/started.
	dir, err := terraria.InstallDir(terraria.Kind(kind))
	if err != nil {
		return terraria.ServerInstall{}, err
	}
	return terraria.ServerInstall{Kind: terraria.Kind(kind), Dir: dir}, nil
}

// --- Settings ---------------------------------------------------------------

// GetSettings returns persisted user settings.
func (a *App) GetSettings() settings.Settings { return settings.Load() }

// SetSteamAPIKey stores the Steam Web API key used for Workshop search.
func (a *App) SetSteamAPIKey(key string) error {
	s := settings.Load()
	s.SteamAPIKey = key
	return settings.Save(s)
}

// OpenTunnel starts a hyper-tunnel session for a game and returns the session.
func (a *App) OpenTunnel(id, game string) (*tunnel.Session, error) {
	return a.tunnel.Open(a.ctx, id, tunnel.Game(game))
}

// CloseTunnel gracefully tears the active tunnel down (never kills the server).
func (a *App) CloseTunnel() error {
	return a.tunnel.Close(a.ctx)
}

// TunnelStatus returns the current session snapshot (nil if none).
func (a *App) TunnelStatus() *tunnel.Session {
	return a.tunnel.Current()
}

// TokenStatus is the countdown snapshot for the UI. RemainingSeconds is derived
// from the server-authoritative grant, never the local wall clock.
type TokenStatus struct {
	Session          *tunnel.Session `json:"session"`
	RemainingSeconds int             `json:"remainingSeconds"`
}

// GetTokenStatus returns the current server-authoritative time remaining.
func (a *App) GetTokenStatus() TokenStatus {
	return TokenStatus{
		Session:          a.tunnel.Current(),
		RemainingSeconds: int(a.tunnel.Remaining().Seconds()),
	}
}

// RedeemAdToken exchanges a verified ad-completion callback token for more tunnel
// time. The new expiry comes back from the server; the timers reschedule off it.
func (a *App) RedeemAdToken(adToken string) (*tunnel.Session, error) {
	if _, err := a.tunnel.Redeem(a.ctx, adToken); err != nil {
		return nil, err
	}
	return a.tunnel.Current(), nil
}

// BroadcastToServer writes a console command to a running server's stdin — used
// by the token-warning routine to inject the in-game "15 minutes left" alert.
func (a *App) BroadcastToServer(id, command string) error {
	return a.servers.SendCommand(id, command)
}
