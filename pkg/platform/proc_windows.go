//go:build windows

package platform

import (
	"os/exec"
	"syscall"
)

// HideWindow stops a child process from flashing a console window on screen —
// SteamCMD and Java both spawn one by default on Windows.
//
// We use CREATE_NO_WINDOW (not the STARTF_USESHOWWINDOW/SW_HIDE "HideWindow"
// flag): SW_HIDE combined with redirected stdin makes .NET's Console.ReadLine()
// see no attached console and return EOF immediately — which makes an
// interactive server like TerrariaServer.exe exit the moment it reaches its
// command prompt. CREATE_NO_WINDOW gives the child no console window while
// keeping the redirected stdin pipe fully functional, so console commands keep
// working. We also avoid CREATE_NEW_PROCESS_GROUP, which isn't needed (shutdown
// goes through a graceful console command, then Kill).
func HideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= 0x08000000 // CREATE_NO_WINDOW
}
