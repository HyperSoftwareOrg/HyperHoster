// Package platform centralises every operating-system difference the rest of
// the backend depends on: where the hidden ".hyperhoster" root lives, how the
// current OS/arch names map onto vendor download URLs, and how compressed
// runtimes are unpacked. Keeping this in one place means the steamcmd, java,
// tunnel and gameserver modules never touch runtime.GOOS directly.
package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// OS is a normalised operating-system identifier used across the app.
type OS string

const (
	Windows OS = "windows"
	MacOS   OS = "darwin"
	Linux   OS = "linux"
)

// Arch is a normalised CPU-architecture identifier.
type Arch string

const (
	AMD64 Arch = "amd64"
	ARM64 Arch = "arm64"
)

// Current returns the normalised OS for the running process.
func Current() OS { return OS(runtime.GOOS) }

// CurrentArch returns the normalised architecture for the running process.
func CurrentArch() Arch {
	switch runtime.GOARCH {
	case "arm64":
		return ARM64
	default:
		// 386/amd64 collapse to amd64 — vendors ship 64-bit binaries only.
		return AMD64
	}
}

// Supported reports whether we recognise the host platform. Anything else is a
// hard error surfaced to the UI rather than a silent mis-download.
func Supported() bool {
	switch Current() {
	case Windows, MacOS, Linux:
		return true
	default:
		return false
	}
}

// ExeName appends the platform executable extension (".exe" on Windows).
func ExeName(base string) string {
	if Current() == Windows {
		return base + ".exe"
	}
	return base
}

// HomeDir resolves the hidden per-user configuration root: "~/.hyperhoster".
// Every downloaded binary, runtime and server world lives beneath it so the app
// never writes outside its own sandbox or edits global state.
func HomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	return filepath.Join(home, ".hyperhoster"), nil
}

// SubDir returns an absolute path beneath the hidden root, creating every
// segment with 0o755 permissions. Callers get a ready-to-use directory.
func SubDir(parts ...string) (string, error) {
	root, err := HomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(append([]string{root}, parts...)...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}
	return dir, nil
}

// BinDir is where third-party tool binaries (steamcmd, etc.) are isolated.
func BinDir(tool string) (string, error) { return SubDir("bin", tool) }

// RuntimesDir is where isolated language runtimes (java) are unpacked.
func RuntimesDir(parts ...string) (string, error) {
	return SubDir(append([]string{"runtimes"}, parts...)...)
}

// ServersDir is the sandboxed root for provisioned game-server worlds.
func ServersDir(parts ...string) (string, error) {
	return SubDir(append([]string{"servers"}, parts...)...)
}

// Exists reports whether a path is present on disk without leaking the error
// type — handy for "is this already installed?" checks.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
