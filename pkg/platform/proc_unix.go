//go:build !windows

package platform

import (
	"os/exec"
	"syscall"
)

// HideWindow places the child in its own process group so signals can be
// delivered to the whole group on shutdown. There is no console window to hide
// on macOS or Linux, so the "hide" half is a no-op here.
func HideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}
