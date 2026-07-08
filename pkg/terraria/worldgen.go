package terraria

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"hyperhoster/pkg/platform"
)

// EnsureWorld generates the server's world up front, retrying on transient
// crashes. Terraria's world generator can crash non-deterministically (notably
// under CPU emulation, e.g. x64 Terraria on Windows-on-ARM), so a single failed
// attempt is not fatal — we clear the partial output and try again. Once a world
// exists it is saved to disk and every subsequent launch just loads it, so this
// runs at most once per server. On a healthy host it succeeds on the first try.
//
// onLog receives progress/attempt lines for the UI (already filtered of the
// noisy per-percent spam).
func (m *Manager) EnsureWorld(ctx context.Context, inst ServerInstall, cfg Config, maxAttempts int, onLog func(string)) error {
	if maxAttempts <= 0 {
		maxAttempts = 10
	}
	cfg = cfg.withDefaults()

	worldsDir := filepath.Join(inst.Dir, "Worlds")
	if err := os.MkdirAll(worldsDir, 0o755); err != nil {
		return err
	}
	worldFile := filepath.Join(worldsDir, sanitize(cfg.World.Name)+".wld")
	if platform.Exists(worldFile) {
		emit(onLog, "world already generated — skipping generation")
		return nil
	}

	cfgPath := filepath.Join(inst.Dir, "serverconfig.txt")
	if err := writeServerConfig(cfgPath, worldsDir, cfg); err != nil {
		return err
	}
	command, args, err := resolveLaunch(inst, cfgPath)
	if err != nil {
		return err
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		emit(onLog, fmt.Sprintf("world-gen attempt %d/%d…", attempt, maxAttempts))
		ok := generateOnce(ctx, inst.Dir, command, args, onLog)
		if ok && platform.Exists(worldFile) {
			emit(onLog, "world generated successfully")
			return nil
		}
		// Clear any partial output so the next attempt starts clean.
		_ = os.RemoveAll(worldsDir)
		_ = os.MkdirAll(worldsDir, 0o755)
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return fmt.Errorf("terraria: world generation failed after %d attempts (the game's generator is crashing on this host)", maxAttempts)
}

// generateOnce launches the server once purely to generate + save the world,
// then issues "exit" to stop it cleanly. Returns true if the server reached the
// ready state (which means the world was generated and saved).
func generateOnce(ctx context.Context, dir, command string, args []string, onLog func(string)) bool {
	genCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(genCtx, command, args...)
	cmd.Dir = dir
	platform.HideWindow(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return false
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		emit(onLog, "failed to launch generator: "+err.Error())
		return false
	}

	outcome := make(chan bool, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			if meaningfulGenLine(line) {
				emit(onLog, line)
			}
			switch {
			case strings.Contains(line, "Server started"):
				// World is generated + saved; ask it to save & quit.
				_, _ = io.WriteString(stdin, "exit\n")
				select {
				case outcome <- true:
				default:
				}
			case strings.Contains(line, "Server crash"), strings.Contains(line, "Unhandled exception"):
				select {
				case outcome <- false:
				default:
				}
			}
		}
	}()

	done := make(chan struct{})
	go func() { _, _ = cmd.Process.Wait(); close(done) }()

	var ok bool
	select {
	case ok = <-outcome:
	case <-done:
		ok = false // exited before we saw a result
	case <-genCtx.Done():
		ok = false
	}

	// Make sure the process is gone before the next attempt reuses the files.
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
	return ok
}

// meaningfulGenLine filters out the thousands of "… - 12.3%" progress lines so
// the UI log stays readable, keeping phase banners and errors.
func meaningfulGenLine(line string) bool {
	l := strings.TrimSpace(line)
	if l == "" {
		return false
	}
	// Drop lines that are just a percentage progress tick.
	if strings.HasSuffix(l, "%") {
		return false
	}
	return true
}

func emit(onLog func(string), msg string) {
	if onLog != nil {
		onLog(msg)
	}
}
