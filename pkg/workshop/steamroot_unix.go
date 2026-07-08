//go:build !windows

package workshop

import (
	"os"
	"path/filepath"
	"runtime"
)

// steamRoots resolves likely Steam install directories on macOS/Linux.
func steamRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var candidates []string
	if runtime.GOOS == "darwin" {
		candidates = []string{filepath.Join(home, "Library", "Application Support", "Steam")}
	} else { // linux
		candidates = []string{
			filepath.Join(home, ".steam", "steam"),
			filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".steam", "root"),
		}
	}
	var roots []string
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			roots = append(roots, c)
		}
	}
	return roots
}
