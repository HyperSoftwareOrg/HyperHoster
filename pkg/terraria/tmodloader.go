package terraria

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"hyperhoster/pkg/platform"
	"hyperhoster/pkg/steamcmd"
)

// provisionTModLoader installs the modded server via anonymous SteamCMD
// (app 1281930). SteamCMD self-updates and validates, so no explicit version is
// needed — it always lands the latest published build.
func (m *Manager) provisionTModLoader(ctx context.Context, dir string, out *os.File) (ServerInstall, error) {
	if m.steam == nil {
		return ServerInstall{}, fmt.Errorf("terraria tmodloader: SteamCMD manager not configured")
	}
	if err := m.steam.EnsureInstalled(ctx); err != nil {
		return ServerInstall{}, err
	}
	if err := m.steam.InstallApp(ctx, steamcmd.TModLoaderServer.ID, dir, out); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria tmodloader: %w", err)
	}

	inst := ServerInstall{Kind: TModLoader, Dir: dir, Version: "steam:" + steamcmd.TModLoaderServer.ID}
	if _, _, err := tmodloaderLaunch(dir, filepath.Join(dir, "serverconfig.txt")); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria tmodloader: install incomplete: %w", err)
	}
	return inst, nil
}

// tmodloaderScript is the official headless launcher shipped in the depot. It
// locates tModLoader's bundled .NET runtime and starts the server, forwarding
// stdin — so console commands (including the tunnel-expiry warning) reach it.
func tmodloaderScript(dir string) string {
	if platform.Current() == platform.Windows {
		return filepath.Join(dir, "start-tModLoaderServer.bat")
	}
	return filepath.Join(dir, "start-tModLoaderServer.sh")
}

// tmodloaderLaunch resolves the launch command for the modded server.
//   - "-config"           makes it non-interactive
//   - "-nosteam"          runs standalone (no Steam client needed)
//   - "-tmlsavedirectory" pins tModLoader's save dir (Worlds/, Mods/,
//     enabled.json) inside the sandbox, so the mods HyperHoster manages are the
//     mods the server loads.
func tmodloaderLaunch(dir, cfgPath string) (string, []string, error) {
	script := tmodloaderScript(dir)
	if !platform.Exists(script) {
		return "", nil, fmt.Errorf("launcher %q missing — provision first", filepath.Base(script))
	}
	args := []string{"-config", cfgPath, "-nosteam", "-tmlsavedirectory", dir}
	if platform.Current() == platform.Windows {
		// Run the .bat through cmd so its dotnet-locating logic executes; stdin
		// passes through cmd → batch → dotnet server.
		return "cmd", append([]string{"/c", script}, args...), nil
	}
	_ = os.Chmod(script, 0o755)
	return script, args, nil
}

// ModsDir is where tModLoader looks for mods when -tmlsavedirectory points at the
// install: "<dir>/Mods". Drop .tmod files here (or subscribe via Workshop) and
// list their internal names in the enabled set.
func ModsDir(inst ServerInstall) string {
	return filepath.Join(inst.Dir, "Mods")
}

// WriteEnabledMods writes the Mods/enabled.json that tModLoader reads to decide
// which installed mods to load. This is precisely how the server "determines
// what mods to use": the .tmod files present in Mods/ are the catalogue, and
// enabled.json (a JSON array of internal names) is the on/off switch for each.
func WriteEnabledMods(inst ServerInstall, mods []string) error {
	if inst.Kind != TModLoader {
		return fmt.Errorf("terraria: enabled mods only apply to tModLoader")
	}
	modsDir := ModsDir(inst)
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		return err
	}
	if mods == nil {
		mods = []string{}
	}
	data, err := json.MarshalIndent(mods, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(modsDir, "enabled.json"), data, 0o644)
}
