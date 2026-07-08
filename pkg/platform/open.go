package platform

import (
	"fmt"
	"os/exec"
)

// OpenPath opens a file or folder in the host's default handler (the file
// explorer for a directory). Used by the UI's "reveal sandbox folder" action.
// It launches and returns immediately — it does not wait for the handler.
func OpenPath(path string) error {
	var cmd *exec.Cmd
	switch Current() {
	case Windows:
		cmd = exec.Command("explorer", path)
	case MacOS:
		cmd = exec.Command("open", path)
	case Linux:
		cmd = exec.Command("xdg-open", path)
	default:
		return fmt.Errorf("open: unsupported OS")
	}
	// explorer.exe returns a non-zero exit code even on success, so we only
	// care whether the process launched — never Wait on it.
	return cmd.Start()
}
