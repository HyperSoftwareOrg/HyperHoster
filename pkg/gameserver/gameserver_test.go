package gameserver

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain doubles the test binary as a fake game server: when HH_HELPER=1 it
// reads stdin and echoes each line, exiting cleanly on "stop". This lets the
// tests drive a real child process cross-platform without shipping a fixture.
func TestMain(m *testing.M) {
	if os.Getenv("HH_HELPER") == "1" {
		helperServer()
		return
	}
	os.Exit(m.Run())
}

func helperServer() {
	fmt.Println("helper ready")
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := sc.Text()
		fmt.Println("recv: " + line)
		if line == "stop" || line == "exit" {
			fmt.Println("saving world; stopping")
			return
		}
	}
}

// TestStdinInjectionAndGracefulStop proves the two things Prompt 3 relies on:
// (1) Broadcast delivers a command into a running server's stdin, and (2) the
// server's console output is streamed back — then a graceful Stop lands.
func TestStdinInjectionAndGracefulStop(t *testing.T) {
	mgr := New()
	logs := make(chan string, 128)
	mgr.OnLog(func(_ , line string) { logs <- line })

	_, err := mgr.Start(Spec{
		ID:      "srv1",
		Name:    "test server",
		Command: os.Args[0],
		Env:     append(os.Environ(), "HH_HELPER=1"),
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitForLog(t, logs, "helper ready")

	// The warning routine's delivery path: inject a console command via stdin.
	if n := mgr.Broadcast("say 15 minutes left"); n != 1 {
		t.Fatalf("Broadcast reached %d servers, want 1", n)
	}
	waitForLog(t, logs, "recv: say 15 minutes left")

	// Graceful stop sends "stop"; the child saves + exits with status 0.
	inst, ok := mgr.Get("srv1")
	if !ok {
		t.Fatal("instance not found")
	}
	if err := inst.Stop(3 * time.Second); err != nil {
		t.Fatalf("stop: %v", err)
	}
	waitForState(t, inst, StatusStopped, 3*time.Second)
}

func waitForLog(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case line := <-ch:
			if strings.Contains(line, want) {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for log line containing %q", want)
		}
	}
}

func waitForState(t *testing.T, inst *Instance, want Status, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if inst.State() == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("final state = %v, want %v", inst.State(), want)
}
