// Package steamcmd bootstraps and drives Valve's SteamCMD, the command-line
// tool used to provision dedicated servers for Steam titles (Terraria vanilla,
// tModLoader, etc.). It downloads the OS-matched binary into the hidden
// ".hyperhoster/bin/steamcmd" root and runs app installs with anonymous login.
package steamcmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"hyperhoster/pkg/platform"
)

// downloadURL returns Valve's official SteamCMD package URL for the host OS.
// These are the canonical redistributable endpoints Valve documents.
func downloadURL() (string, error) {
	switch platform.Current() {
	case platform.Windows:
		return "https://steamcdn-a.akamaihd.net/client/installer/steamcmd.zip", nil
	case platform.MacOS:
		return "https://steamcdn-a.akamaihd.net/client/installer/steamcmd_osx.tar.gz", nil
	case platform.Linux:
		return "https://steamcdn-a.akamaihd.net/client/installer/steamcmd_linux.tar.gz", nil
	default:
		return "", fmt.Errorf("steamcmd: unsupported OS %q", runtime.GOOS)
	}
}

// archiveName is the local filename we save the download as, matching the
// remote archive's compression so platform.Extract picks the right reader.
func archiveName() string {
	if platform.Current() == platform.Windows {
		return "steamcmd.zip"
	}
	return "steamcmd.tar.gz"
}

// Manager owns the isolated SteamCMD installation.
type Manager struct {
	dir string // ".hyperhoster/bin/steamcmd"
}

// New resolves (and creates) the isolated SteamCMD directory.
func New() (*Manager, error) {
	dir, err := platform.BinDir("steamcmd")
	if err != nil {
		return nil, err
	}
	return &Manager{dir: dir}, nil
}

// binaryPath is the absolute path to the steamcmd launcher for this OS.
//   - Windows: steamcmd.exe
//   - macOS/Linux: steamcmd.sh (wrapper that self-updates the real binary)
func (m *Manager) binaryPath() string {
	if platform.Current() == platform.Windows {
		return filepath.Join(m.dir, "steamcmd.exe")
	}
	return filepath.Join(m.dir, "steamcmd.sh")
}

// Installed reports whether the SteamCMD launcher is already unpacked.
func (m *Manager) Installed() bool {
	return platform.Exists(m.binaryPath())
}

// EnsureInstalled downloads and extracts SteamCMD if it is not already present.
// It is safe to call on every launch — a no-op once installed.
func (m *Manager) EnsureInstalled(ctx context.Context) error {
	if m.Installed() {
		return nil
	}

	url, err := downloadURL()
	if err != nil {
		return err
	}

	archive := filepath.Join(m.dir, archiveName())
	if err := platform.Download(ctx, url, archive); err != nil {
		return fmt.Errorf("steamcmd: %w", err)
	}
	defer os.Remove(archive)

	if err := platform.Extract(archive, m.dir); err != nil {
		return fmt.Errorf("steamcmd: extract: %w", err)
	}

	// On Unix the shell wrapper must be executable.
	if platform.Current() != platform.Windows {
		if err := os.Chmod(m.binaryPath(), 0o755); err != nil {
			return fmt.Errorf("steamcmd: chmod launcher: %w", err)
		}
	}

	if !m.Installed() {
		return fmt.Errorf("steamcmd: launcher missing after extract at %s", m.binaryPath())
	}
	return nil
}

// InstallApp runs the canonical anonymous-login install for a Steam app id into
// installDir, validating the files, then quits. stdout/stderr are streamed to
// the supplied writer so the UI can show live progress.
//
//	steamcmd +force_install_dir <dir> +login anonymous +app_update <id> validate +quit
func (m *Manager) InstallApp(ctx context.Context, appID, installDir string, out *os.File) error {
	if !m.Installed() {
		return fmt.Errorf("steamcmd: not installed — call EnsureInstalled first")
	}
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return err
	}

	args := []string{
		"+force_install_dir", installDir,
		"+login", "anonymous",
		"+app_update", appID, "validate",
		"+quit",
	}

	cmd := exec.CommandContext(ctx, m.binaryPath(), args...)
	cmd.Dir = m.dir
	if out != nil {
		cmd.Stdout = out
		cmd.Stderr = out
	}
	platform.HideWindow(cmd) // suppresses the console flash on Windows; no-op elsewhere

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("steamcmd: app_update %s failed: %w", appID, err)
	}
	return nil
}

// Dir exposes the isolated install directory (used by higher-level provisioners).
func (m *Manager) Dir() string { return m.dir }

// DownloadWorkshopItem fetches a Steam Workshop item anonymously and returns the
// directory SteamCMD unpacked it into. Free apps (like tModLoader, app 1281930)
// permit anonymous workshop downloads, so no account is needed.
//
//	steamcmd +login anonymous +workshop_download_item <appID> <itemID> +quit
func (m *Manager) DownloadWorkshopItem(ctx context.Context, appID, itemID string, out *os.File) (string, error) {
	if err := m.EnsureInstalled(ctx); err != nil {
		return "", err
	}
	args := []string{
		"+login", "anonymous",
		"+workshop_download_item", appID, itemID,
		"+quit",
	}
	cmd := exec.CommandContext(ctx, m.binaryPath(), args...)
	cmd.Dir = m.dir
	if out != nil {
		cmd.Stdout = out
		cmd.Stderr = out
	}
	platform.HideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("steamcmd: workshop_download_item %s failed: %w", itemID, err)
	}
	// SteamCMD unpacks into <install>/steamapps/workshop/content/<appID>/<itemID>.
	dir := filepath.Join(m.dir, "steamapps", "workshop", "content", appID, itemID)
	if !platform.Exists(dir) {
		return "", fmt.Errorf("steamcmd: workshop item %s not found after download", itemID)
	}
	return dir, nil
}
