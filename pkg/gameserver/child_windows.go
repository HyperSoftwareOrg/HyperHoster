//go:build windows

package gameserver

import (
	"io"
	"os/exec"

	"hyperhoster/pkg/platform"
)

// execChild runs the server with plain pipes (CREATE_NO_WINDOW, no hidden
// console). A native .NET console server like TerrariaServer.exe returns EOF from
// Console.ReadLine on an idle redirected stdin and exits — the gameserver's
// StdinKeepAlive (a periodic blank line) prevents that.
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
	platform.HideWindow(cmd) // CREATE_NO_WINDOW — keeps redirected stdin working

	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout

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
	return c.cmd.Process.Kill()
}
