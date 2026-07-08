//go:build !windows

package gameserver

import (
	"io"
	"os/exec"
	"syscall"

	"hyperhoster/pkg/platform"
)

// execChild runs the server with plain pipes. On Unix this works for headless
// servers (they block on a redirected stdin rather than exiting), so no
// pseudo-console is needed.
type execChild struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out io.Reader
}

func startChild(spec Spec) (child, error) {
	cmd := exec.Command(spec.Command, spec.Args...)
	cmd.Dir = spec.WorkDir
	if spec.Env != nil {
		cmd.Env = spec.Env
	}
	platform.HideWindow(cmd) // puts the child in its own process group

	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout // fold stderr into the same console stream

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &execChild{cmd: cmd, in: in, out: out}, nil
}

func (c *execChild) Stdin() io.Writer  { return c.in }
func (c *execChild) Stdout() io.Reader { return c.out }
func (c *execChild) Wait() error       { return c.cmd.Wait() }

func (c *execChild) Kill() error {
	if c.cmd.Process == nil {
		return nil
	}
	// Signal the whole process group (Setpgid was set via platform.HideWindow),
	// so wrapper scripts and their children get it too; fall back to a hard kill.
	if pgid, err := syscall.Getpgid(c.cmd.Process.Pid); err == nil {
		if err := syscall.Kill(-pgid, syscall.SIGTERM); err == nil {
			return nil
		}
	}
	return c.cmd.Process.Kill()
}
