package steamcmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"

	"hyperhoster/pkg/platform"
)

// App identifies a dedicated-server package installable through SteamCMD's
// anonymous login. AppID is Valve's Steam application id.
type App struct {
	ID   string
	Name string
}

// Known dedicated-server app ids that permit ANONYMOUS download. tModLoader
// (app 1281930) is free, so anonymous login works and SteamCMD auto-updates and
// validates it. NOTE: the base Terraria game (app 105600) is NOT anonymous — it
// requires ownership — so vanilla Terraria servers are fetched directly from
// terraria.org instead (see pkg/terraria), not through this module.
var (
	TModLoaderServer = App{ID: "1281930", Name: "tModLoader Dedicated Server"}
)

// Setup is the full bootstrap: it ensures the OS-matched SteamCMD is unpacked,
// then verifies it by letting it self-update once. SteamCMD ships as a small
// bootstrapper that downloads the rest of itself on first run, so this both
// proves the binary works and primes it for fast subsequent installs.
//
// It mirrors java.Manager.Provision: nothing is considered ready until it has
// actually run.
func (m *Manager) Setup(ctx context.Context, out *os.File) error {
	if err := m.EnsureInstalled(ctx); err != nil {
		return err
	}
	return m.Verify(ctx, out)
}

// Verify runs "steamcmd +login anonymous +quit". First run triggers the
// self-update; a clean exit confirms the toolchain is functional on this host.
func (m *Manager) Verify(ctx context.Context, out *os.File) error {
	if !m.Installed() {
		return fmt.Errorf("steamcmd: not installed — call EnsureInstalled first")
	}

	cmd := exec.CommandContext(ctx, m.binaryPath(), "+login", "anonymous", "+quit")
	cmd.Dir = m.dir
	var buf bytes.Buffer
	if out != nil {
		cmd.Stdout = out
		cmd.Stderr = out
	} else {
		cmd.Stdout = &buf
		cmd.Stderr = &buf
	}
	platform.HideWindow(cmd)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("steamcmd: verify failed: %w", err)
	}
	return nil
}

// InstallGame is the convenience wrapper over InstallApp for a catalogued App,
// resolving a sandboxed install directory under ~/.hyperhoster/servers/<name>.
func (m *Manager) InstallGame(ctx context.Context, app App, out *os.File) (string, error) {
	installDir, err := platform.ServersDir(app.ID)
	if err != nil {
		return "", err
	}
	if err := m.InstallApp(ctx, app.ID, installDir, out); err != nil {
		return "", err
	}
	return installDir, nil
}
