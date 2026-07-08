// Package gameserver launches and supervises game-server processes (Minecraft
// java jars, Terraria / tModLoader binaries) as background children of the app,
// independent of the UI thread. It captures console output, exposes a way to
// write commands to the server's stdin (used to broadcast the tunnel-expiry
// warning), and shuts processes down cleanly so worlds are never corrupted.
package gameserver

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// child is a running server process. On Unix it's a pipe-backed exec.Cmd; on
// Windows it runs under a pseudo-console (ConPTY) so interactive console servers
// like TerrariaServer.exe — which exit immediately on a plain redirected stdin —
// keep running and accept console commands. startChild is implemented per-OS.
type child interface {
	Stdin() io.Writer  // write console commands here
	Stdout() io.Reader // read console output (already de-escaped on Windows)
	Wait() error       // block until exit; non-nil error on non-zero exit
	Kill() error       // force-terminate
}

// Status is the lifecycle state of a supervised process.
type Status string

const (
	StatusStopped  Status = "stopped"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusCrashed  Status = "crashed"
)

// Spec fully describes how to launch a server. It is deliberately transport- and
// game-agnostic: the java and steamcmd provisioners build the right Spec.
type Spec struct {
	ID      string   // stable server identifier
	Name    string   // human label for the UI
	Command string   // absolute path to the executable (e.g. isolated java bin)
	Args    []string // arguments (e.g. -Xmx4G -jar server.jar nogui)
	WorkDir string   // sandboxed working directory (the server world root)
	Env     []string // process-scoped environment (nil = inherit os.Environ)
	// StopCommand is the console command that cleanly saves & exits this server
	// (Terraria: "exit", Minecraft: "stop"). Defaults to "exit".
	StopCommand string
	// StdinKeepAlive, if > 0, writes a blank line to the server's stdin at this
	// interval. Windows .NET console servers (TerrariaServer.exe) return EOF from
	// an idle redirected stdin and exit; a periodic blank line keeps them alive.
	StdinKeepAlive time.Duration
}

// Instance is a running (or finished) server process.
type Instance struct {
	spec    Spec
	proc    child
	done    chan struct{} // closed by reap() when the process exits
	status  Status
	mu      sync.Mutex
	stdinMu sync.Mutex // serialises stdin writes (commands + keep-alive)

	// onLog receives every console line; onStatus receives lifecycle changes.
	onLog    func(id, line string)
	onStatus func(id string, s Status)
}

// Manager supervises all running instances.
type Manager struct {
	mu        sync.RWMutex
	instances map[string]*Instance
	onLog     func(id, line string)
	onStatus  func(id string, s Status)
}

// New builds an empty process manager.
func New() *Manager {
	return &Manager{instances: make(map[string]*Instance)}
}

// OnLog / OnStatus wire console + lifecycle streams to the app layer (Wails
// events). Set them once at startup.
func (m *Manager) OnLog(fn func(id, line string))      { m.mu.Lock(); m.onLog = fn; m.mu.Unlock() }
func (m *Manager) OnStatus(fn func(id string, s Status)) { m.mu.Lock(); m.onStatus = fn; m.mu.Unlock() }

// Start launches a server from its Spec and begins streaming its console.
func (m *Manager) Start(spec Spec) (*Instance, error) {
	if spec.Command == "" {
		return nil, fmt.Errorf("gameserver: empty command for %q", spec.ID)
	}

	m.mu.Lock()
	if existing, ok := m.instances[spec.ID]; ok && existing.State() == StatusRunning {
		m.mu.Unlock()
		return nil, fmt.Errorf("gameserver: %q is already running", spec.ID)
	}
	inst := &Instance{spec: spec, status: StatusStarting, onLog: m.onLog, onStatus: m.onStatus}
	m.instances[spec.ID] = inst
	m.mu.Unlock()

	if err := inst.launch(); err != nil {
		inst.setStatus(StatusCrashed)
		return nil, err
	}
	return inst, nil
}

// States returns a snapshot of every supervised instance's status, keyed by id.
func (m *Manager) States() map[string]Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]Status, len(m.instances))
	for id, inst := range m.instances {
		out[id] = inst.State()
	}
	return out
}

// Get returns a supervised instance by id.
func (m *Manager) Get(id string) (*Instance, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	inst, ok := m.instances[id]
	return inst, ok
}

// SendCommand writes a line to a running server's stdin. This is how the
// 15-minute tunnel-expiry alert is injected in-game, e.g.:
//
//	mgr.SendCommand(id, `say [HyperHoster] 15 mins of tunnel time left!`)
func (m *Manager) SendCommand(id, command string) error {
	inst, ok := m.Get(id)
	if !ok {
		return fmt.Errorf("gameserver: no such server %q", id)
	}
	return inst.Send(command)
}

// Broadcast writes a console command to the stdin of every running server and
// returns how many received it. This is the delivery path for the tunnel
// expiry warning — it injects the alert into each live server's console.
func (m *Manager) Broadcast(command string) int {
	m.mu.RLock()
	insts := make([]*Instance, 0, len(m.instances))
	for _, inst := range m.instances {
		insts = append(insts, inst)
	}
	m.mu.RUnlock()

	sent := 0
	for _, inst := range insts {
		if inst.State() == StatusRunning {
			if err := inst.Send(command); err == nil {
				sent++
			}
		}
	}
	return sent
}

// Stop gracefully stops a single server by id (no-op if unknown/stopped).
func (m *Manager) Stop(id string, timeout time.Duration) error {
	inst, ok := m.Get(id)
	if !ok {
		return fmt.Errorf("gameserver: no such server %q", id)
	}
	return inst.Stop(timeout)
}

// StopAll gracefully stops every running instance. Called on app shutdown.
func (m *Manager) StopAll(timeout time.Duration) {
	m.mu.RLock()
	insts := make([]*Instance, 0, len(m.instances))
	for _, inst := range m.instances {
		insts = append(insts, inst)
	}
	m.mu.RUnlock()
	for _, inst := range insts {
		_ = inst.Stop(timeout)
	}
}

// --- Instance methods ------------------------------------------------------

func (i *Instance) launch() error {
	c, err := startChild(i.spec)
	if err != nil {
		return fmt.Errorf("gameserver: start %q: %w", i.spec.Command, err)
	}
	i.mu.Lock()
	i.proc = c
	i.done = make(chan struct{})
	i.mu.Unlock()
	i.setStatus(StatusRunning)

	go i.pump(c.Stdout())
	go i.reap()
	if i.spec.StdinKeepAlive > 0 {
		go i.keepAlive(c, i.spec.StdinKeepAlive)
	}
	return nil
}

// keepAlive feeds a blank line to the server's stdin periodically so an idle
// Windows console server doesn't hit EOF and exit. Stops when the process does.
func (i *Instance) keepAlive(c child, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-i.done:
			return
		case <-t.C:
			if i.State() != StatusRunning {
				return
			}
			i.stdinMu.Lock()
			_, _ = io.WriteString(c.Stdin(), "\n")
			i.stdinMu.Unlock()
		}
	}
}

// pump streams console output line-by-line to the log callback. When a stdin
// keep-alive is active it suppresses the bare ": " prompt echoes the blank lines
// produce, so the console stays readable.
func (i *Instance) pump(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if i.spec.StdinKeepAlive > 0 {
			if t := strings.TrimRight(strings.TrimLeft(line, ": "), " \t"); t == "" {
				continue // keep-alive prompt echo — drop it
			}
		}
		if i.onLog != nil {
			i.onLog(i.spec.ID, line)
		}
	}
}

// reap waits for exit (the single Wait) and records the final status.
func (i *Instance) reap() {
	err := i.proc.Wait()
	close(i.done)
	if i.State() == StatusStopping {
		i.setStatus(StatusStopped)
		return
	}
	if err != nil {
		i.setStatus(StatusCrashed)
		return
	}
	i.setStatus(StatusStopped)
}

// Send writes a command line to the process stdin.
func (i *Instance) Send(command string) error {
	i.mu.Lock()
	p := i.proc
	i.mu.Unlock()
	if p == nil || i.State() != StatusRunning {
		return fmt.Errorf("gameserver: %q is not accepting input", i.spec.ID)
	}
	i.stdinMu.Lock()
	_, err := io.WriteString(p.Stdin(), command+"\n")
	i.stdinMu.Unlock()
	return err
}

// Stop attempts a graceful shutdown (the server's console stop command first),
// escalating to a force-kill only if the process ignores it past the timeout.
func (i *Instance) Stop(timeout time.Duration) error {
	if i.State() != StatusRunning {
		return nil
	}
	i.setStatus(StatusStopping)
	_ = i.Send(gracefulCommand(i.spec))

	select {
	case <-i.done:
		return nil
	case <-time.After(timeout):
		return i.proc.Kill()
	}
}

// State returns the current lifecycle status.
func (i *Instance) State() Status {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.status
}

func (i *Instance) setStatus(s Status) {
	i.mu.Lock()
	i.status = s
	fn := i.onStatus
	id := i.spec.ID
	i.mu.Unlock()
	if fn != nil {
		fn(id, s)
	}
}

// gracefulCommand is the console command that cleanly saves and exits — from the
// Spec, defaulting to "exit" (vanilla/tModLoader/TShock all understand it).
func gracefulCommand(spec Spec) string {
	if spec.StopCommand != "" {
		return spec.StopCommand
	}
	return "exit"
}
