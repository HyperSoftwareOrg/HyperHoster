// Package terraria provisions and launches Terraria dedicated servers in three
// flavours, each from its correct upstream source:
//
//   - Vanilla    — the official dedicated-server zip from terraria.org.
//   - TModLoader — the modded server, via anonymous SteamCMD (app 1281930).
//   - TShock     — the plugin/admin server, from GitHub (Pryaxis/TShock) releases.
//
// It composes the existing engines (pkg/steamcmd, pkg/platform) and produces a
// gameserver.Spec so the process supervisor launches the server, streams its
// console, and can inject the tunnel-expiry warning into its stdin. All installs
// live under the sandboxed ~/.hyperhoster/servers root.
package terraria

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"hyperhoster/pkg/gameserver"
	"hyperhoster/pkg/platform"
	"hyperhoster/pkg/steamcmd"
)

// stdinKeepAlive is the interval at which the supervisor feeds a blank line to
// the server console. On Windows the native TerrariaServer.exe exits on an idle
// redirected stdin (Console.ReadLine returns EOF); a sub-second keep-alive
// prevents that. Unix servers block correctly, so no keep-alive is needed.
func stdinKeepAlive() time.Duration {
	if platform.Current() == platform.Windows {
		return 700 * time.Millisecond
	}
	return 0
}

// Kind identifies a Terraria server flavour.
type Kind string

const (
	Vanilla    Kind = "vanilla"
	TModLoader Kind = "tmodloader"
	TShock     Kind = "tshock"
)

// DefaultPort is Terraria's canonical listen port (also mapped in pkg/tunnel).
const DefaultPort = 7777

// WorldConfig describes the world a server hosts. It maps onto Terraria 1.4.4's
// full world-creation surface: size, difficulty (incl. Journey), evil biome, a
// free-text seed, and the recognised secret seeds — which can be combined.
type WorldConfig struct {
	Name       string `json:"name"`       // world/display name
	Size       int    `json:"size"`       // 1 small, 2 medium, 3 large
	Difficulty int    `json:"difficulty"` // 0 classic, 1 expert, 2 master, 3 journey
	Evil       string `json:"evil"`       // "random" | "corruption" | "crimson"
	AutoCreate bool   `json:"autoCreate"` // generate the world if it doesn't exist
	Seed       string `json:"seed"`       // free-text world seed (appended to secrets)

	// SecretSeeds are the special-world keys to enable. Terraria activates a
	// secret world by keywords in the seed text, and MULTIPLE can be combined
	// (e.g. "for the worthy" + "not the bees"). "getfixedboi" is the everything
	// combo and supersedes the rest. Recognised keys:
	//   drunk, worthy, bees, celebration, constant, notraps, dontdigup, remix,
	//   getfixedboi
	SecretSeeds []string `json:"secretSeeds"`
}

// Config drives both serverconfig.txt generation and launch.
type Config struct {
	ServerName string      `json:"serverName"`
	Port       int         `json:"port"`
	MaxPlayers int         `json:"maxPlayers"`
	Password   string      `json:"password"`
	MOTD       string      `json:"motd"`
	Secure     bool        `json:"secure"`  // anti-cheat (default on)
	UPnP       bool        `json:"upnp"`    // auto port-forward (default off — we tunnel)
	NPCStream  int         `json:"npcStream"` // 0 disables NPC update stream throttling
	Language   string      `json:"language"`
	World      WorldConfig `json:"world"`

	// Mods lists the tModLoader mod internal names to enable (written to the
	// Mods/enabled.json the loader reads). Ignored for vanilla/TShock.
	Mods []string `json:"mods"`
}

// withDefaults fills sensible defaults so a zero Config still boots. Note: the
// zero value of the bool fields (Secure=false, UPnP=false) would be wrong for
// Secure, so callers that build a Config from scratch should set Secure=true;
// StartTerrariaServer does. Here we only normalise the value-required fields.
func (c Config) withDefaults() Config {
	if c.ServerName == "" {
		c.ServerName = "HyperHoster Terraria"
	}
	if c.Port == 0 {
		c.Port = DefaultPort
	}
	if c.MaxPlayers == 0 {
		c.MaxPlayers = 8
	}
	if c.Language == "" {
		c.Language = "en-US"
	}
	if c.World.Name == "" {
		c.World.Name = "World"
	}
	if c.World.Size == 0 {
		c.World.Size = 2
	}
	return c
}

// ServerInstall is a provisioned server on disk.
type ServerInstall struct {
	Kind    Kind   `json:"kind"`
	Dir     string `json:"dir"`
	Version string `json:"version"`
}

// Manager provisions and launches Terraria servers.
type Manager struct {
	steam *steamcmd.Manager // required for the tModLoader (SteamCMD) path
}

// New builds a Manager. steam may be nil if only vanilla/TShock are used.
func New(steam *steamcmd.Manager) *Manager { return &Manager{steam: steam} }

// installDir is the sandboxed root for a given server kind.
func installDir(kind Kind) (string, error) {
	return platform.ServersDir(string(kind))
}

// InstallDir exposes the sandboxed install directory for a kind without
// downloading anything — used to stage mods before the base is provisioned.
func InstallDir(kind Kind) (string, error) { return installDir(kind) }

// Provision downloads and installs the requested server flavour. version is used
// by the vanilla and TShock paths (e.g. "1.4.4.9"); tModLoader ignores it since
// SteamCMD always pulls the latest validated build. out, if non-nil, receives
// live installer output.
func (m *Manager) Provision(ctx context.Context, kind Kind, version string, out *os.File) (ServerInstall, error) {
	dir, err := installDir(kind)
	if err != nil {
		return ServerInstall{}, err
	}
	switch kind {
	case Vanilla:
		return m.provisionVanilla(ctx, dir, version)
	case TModLoader:
		return m.provisionTModLoader(ctx, dir, out)
	case TShock:
		return m.provisionTShock(ctx, dir)
	default:
		return ServerInstall{}, fmt.Errorf("terraria: unknown kind %q", kind)
	}
}

// LaunchSpec writes serverconfig.txt into the install and returns the
// OS-appropriate gameserver.Spec to run it. The resulting process reads console
// commands from stdin, so the tunnel-warning broadcast reaches it directly.
func (m *Manager) LaunchSpec(inst ServerInstall, cfg Config) (gameserver.Spec, error) {
	cfg = cfg.withDefaults()

	worldsDir := filepath.Join(inst.Dir, "Worlds")
	if err := os.MkdirAll(worldsDir, 0o755); err != nil {
		return gameserver.Spec{}, err
	}
	cfgPath := filepath.Join(inst.Dir, "serverconfig.txt")
	if err := writeServerConfig(cfgPath, worldsDir, cfg); err != nil {
		return gameserver.Spec{}, err
	}

	cmd, args, err := resolveLaunch(inst, cfgPath)
	if err != nil {
		return gameserver.Spec{}, err
	}
	return gameserver.Spec{
		ID:             string(inst.Kind),
		Name:           cfg.ServerName,
		Command:        cmd,
		Args:           args,
		WorkDir:        inst.Dir,
		StopCommand:    "exit", // Terraria's console save-and-quit command
		StdinKeepAlive: stdinKeepAlive(),
	}, nil
}

// DetectInstalled scans the sandbox for server flavours already on disk, so the
// UI can show and restart them across app restarts without re-provisioning.
func (m *Manager) DetectInstalled() []ServerInstall {
	var out []ServerInstall
	if dir, err := installDir(Vanilla); err == nil {
		if inst, ok := vanillaDetect(dir); ok {
			out = append(out, inst)
		}
	}
	if dir, err := installDir(TModLoader); err == nil {
		if platform.Exists(tmodloaderScript(dir)) {
			out = append(out, ServerInstall{Kind: TModLoader, Dir: dir, Version: "installed"})
		}
	}
	if dir, err := installDir(TShock); err == nil {
		if _, err := tshockBinary(dir); err == nil {
			out = append(out, ServerInstall{Kind: TShock, Dir: dir, Version: "installed"})
		}
	}
	return out
}

// LaunchSpecFromInstall builds a launch spec for an already-provisioned server,
// reusing its existing serverconfig.txt (so a restart preserves the world and
// settings). Errors if the server was never provisioned/configured.
func (m *Manager) LaunchSpecFromInstall(inst ServerInstall) (gameserver.Spec, error) {
	cfgPath := filepath.Join(inst.Dir, "serverconfig.txt")
	if !platform.Exists(cfgPath) {
		return gameserver.Spec{}, fmt.Errorf("terraria: %s has no serverconfig.txt — provision it first", inst.Kind)
	}
	cmd, args, err := resolveLaunch(inst, cfgPath)
	if err != nil {
		return gameserver.Spec{}, err
	}
	return gameserver.Spec{
		ID:             string(inst.Kind),
		Name:           "Terraria " + string(inst.Kind),
		Command:        cmd,
		Args:           args,
		WorkDir:        inst.Dir,
		StopCommand:    "exit",
		StdinKeepAlive: stdinKeepAlive(),
	}, nil
}

// resolveLaunch picks the executable + argument prefix for a provisioned server.
// The "-savedirectory" flag pins ALL of Terraria's state (worlds, players,
// config, favorites.json) inside the sandbox. Without it the server reaches into
// the user's Documents/My Games/Terraria — which on Windows is often redirected
// into OneDrive, whose background sync intermittently locks files and causes
// non-deterministic NullReferenceException crashes during world generation.
// Pinning it local both fixes that and keeps the server self-contained.
func resolveLaunch(inst ServerInstall, cfgPath string) (string, []string, error) {
	switch inst.Kind {
	case Vanilla:
		bin, err := vanillaBinary(inst)
		if err != nil {
			return "", nil, err
		}
		return bin, []string{"-config", cfgPath, "-savedirectory", inst.Dir}, nil
	case TShock:
		bin, err := tshockBinary(inst.Dir)
		if err != nil {
			return "", nil, err
		}
		return bin, []string{"-config", cfgPath, "-savedirectory", inst.Dir}, nil
	case TModLoader:
		return tmodloaderLaunch(inst.Dir, cfgPath)
	default:
		return "", nil, fmt.Errorf("terraria: unknown kind %q", inst.Kind)
	}
}
