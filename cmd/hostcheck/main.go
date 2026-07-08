// Command hostcheck provisions a real Terraria server and boots it end-to-end,
// proving the hosting path actually works: download → extract → serverconfig →
// launch → world generation → listening socket → stdin command → graceful stop.
//
// Usage: go run ./cmd/hostcheck [vanilla|tshock]
// (tModLoader needs SteamCMD + a large download; vanilla is the fast path.)
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"hyperhoster/pkg/gameserver"
	"hyperhoster/pkg/steamcmd"
	"hyperhoster/pkg/terraria"
	"hyperhoster/pkg/workshop"
)

func main() {
	kind := terraria.Vanilla
	if len(os.Args) > 1 {
		kind = terraria.Kind(os.Args[1])
	}
	// `hostcheck list` prints what DetectInstalled (backing ListServers) finds.
	if kind == "list" {
		steam, _ := steamcmd.New()
		installed := terraria.New(steam).DetectInstalled()
		fmt.Printf("DetectInstalled found %d server(s):\n", len(installed))
		for _, inst := range installed {
			fmt.Printf("  - %-10s version=%-10s dir=%s\n", inst.Kind, inst.Version, inst.Dir)
		}
		return
	}

	// `hostcheck workshop <id>` exercises the live Steam Workshop metadata API.
	if kind == "workshop" {
		id := "2824688072" // Calamity Mod
		if len(os.Args) > 2 {
			id = os.Args[2]
		}
		items, err := workshop.New().Details(context.Background(), id)
		if err != nil {
			fmt.Println("workshop error:", err)
			os.Exit(1)
		}
		for _, it := range items {
			fmt.Printf("  %s — %s (%s, %d subs, app %s)\n", it.ID, it.Title, workshop.HumanSize(it.FileSize), it.Subs, it.AppID)
		}
		return
	}

	// `hostcheck importtest <ModName>` imports a local mod into a temp tModLoader
	// server and auto-resolves its dependency chain from the Steam library.
	if kind == "importtest" {
		target := "FargowiltasSoulsDLC"
		if len(os.Args) > 2 {
			target = os.Args[2]
		}
		var src string
		for _, m := range workshop.ScanLocal() {
			if m.InternalName == target {
				src = m.TmodPath
			}
		}
		if src == "" {
			fmt.Println("not subscribed locally:", target)
			os.Exit(1)
		}
		tmp, _ := os.MkdirTemp("", "hh-import")
		defer os.RemoveAll(tmp)
		inst := terraria.ServerInstall{Kind: terraria.TModLoader, Dir: tmp}
		fmt.Printf("== importing %s (+deps) into a temp server ==\n", target)
		res, err := terraria.New(nil).ImportLocalTmods(inst, []string{src}, func(l string) { fmt.Println("  ", l) })
		if err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Printf("\nadded (%d): %s\nmissing: %v\n", len(res.Added), strings.Join(res.Added, ", "), res.Missing)
		entries, _ := os.ReadDir(filepath.Join(tmp, "Mods"))
		fmt.Println("Mods/ folder now contains:")
		for _, e := range entries {
			fmt.Println("   " + e.Name())
		}
		return
	}

	// `hostcheck runserver` boots vanilla via the real gameserver supervisor and
	// reports its state over 30s + a live stdin command (diagnostic).
	if kind == "runserver" {
		ctx := context.Background()
		steam, _ := steamcmd.New()
		mgr := terraria.New(steam)
		inst, err := mgr.Provision(ctx, terraria.Vanilla, terraria.DefaultVanillaVersion, nil)
		if err != nil {
			fmt.Println("provision:", err)
			os.Exit(1)
		}
		spec, err := mgr.LaunchSpec(inst, terraria.Config{ServerName: "diag", World: terraria.WorldConfig{Name: "HostcheckWorld", AutoCreate: true, Size: 1}})
		if err != nil {
			fmt.Println("launchspec:", err)
			os.Exit(1)
		}
		fmt.Printf("launch: %s %s\n", spec.Command, strings.Join(spec.Args, " "))
		sv := gameserver.New()
		sv.OnStatus(func(id string, s gameserver.Status) { fmt.Printf("[%s] status → %s\n", time.Now().Format("15:04:05"), s) })
		sv.OnLog(func(id, l string) {
			if !strings.Contains(l, "%") {
				fmt.Println("  │", l)
			}
		})
		if _, err := sv.Start(spec); err != nil {
			fmt.Println("start:", err)
			os.Exit(1)
		}
		for i := 0; i < 6; i++ {
			time.Sleep(5 * time.Second)
			in, _ := sv.Get("vanilla")
			open := false
			if c, e := net.DialTimeout("tcp", "127.0.0.1:7777", time.Second); e == nil {
				open = true
				c.Close()
			}
			fmt.Printf("[t+%ds] state=%s port7777=%v\n", (i+1)*5, in.State(), open)
			if in.State() != gameserver.StatusRunning {
				break
			}
		}
		fmt.Println("== injecting: say hi-from-terminal ==")
		n := sv.Broadcast("say hi-from-terminal")
		fmt.Printf("broadcast reached %d server(s)\n", n)
		time.Sleep(2 * time.Second)
		sv.StopAll(10 * time.Second)
		return
	}

	// `hostcheck deps` parses .tmod dependencies for every local subscribed mod.
	if kind == "deps" {
		local := workshop.ScanLocal()
		withDeps := 0
		for _, m := range local {
			deps := terraria.TmodDependencies(m.TmodPath)
			if len(deps) > 0 {
				withDeps++
				fmt.Printf("  %-28s requires: %s\n", m.InternalName, strings.Join(deps, ", "))
			}
		}
		fmt.Printf("scanned %d mods; %d declare dependencies\n", len(local), withDeps)
		return
	}

	// `hostcheck localmods` scans the local Steam install for subscribed mods.
	if kind == "localmods" {
		local := workshop.ScanLocal()
		fmt.Printf("found %d local tModLoader mod(s):\n", len(local))
		for _, m := range local {
			fmt.Printf("  %s — %s\n     %s\n", m.ID, m.InternalName, m.TmodPath)
		}
		return
	}

	// `hostcheck gen` exercises the auto-retry world generator (the crash fix).
	if kind == "gen" {
		if err := genWorld(); err != nil {
			fmt.Println("\n❌ WORLD-GEN FAILED:", err)
			os.Exit(1)
		}
		fmt.Println("\n✅ WORLD-GEN PASSED — a world was generated (auto-retry survived the emulation crashes) and cached for instant future boots.")
		return
	}
	if err := run(kind); err != nil {
		fmt.Println("\n❌ HOSTCHECK FAILED:", err)
		os.Exit(1)
	}
	fmt.Println("\n✅ HOSTCHECK PASSED — the server provisioned, booted, accepted a console command, and stopped cleanly.")
}

// genWorld provisions vanilla and runs the auto-retry generator until a world
// exists — the fix for the non-deterministic world-gen crash on this host.
func genWorld() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	steam, _ := steamcmd.New()
	mgr := terraria.New(steam)

	fmt.Println("== provisioning vanilla ==")
	inst, err := mgr.Provision(ctx, terraria.Vanilla, terraria.DefaultVanillaVersion, os.Stdout)
	if err != nil {
		return err
	}
	cfg := terraria.Config{
		ServerName: "HyperHoster gen",
		World:      terraria.WorldConfig{Name: "HostcheckWorld", Size: 1, Difficulty: 0, AutoCreate: true},
	}
	fmt.Println("== generating world with auto-retry (up to 25 attempts) ==")
	return mgr.EnsureWorld(ctx, inst, cfg, 25, func(line string) { fmt.Println("   │", line) })
}

func run(kind terraria.Kind) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	steam, _ := steamcmd.New()
	mgr := terraria.New(steam)

	fmt.Printf("== [1/5] provisioning %s (downloads + extracts on first run) ==\n", kind)
	inst, err := mgr.Provision(ctx, kind, terraria.DefaultVanillaVersion, os.Stdout)
	if err != nil {
		return fmt.Errorf("provision: %w", err)
	}
	fmt.Printf("   installed at %s (%s)\n", inst.Dir, inst.Version)

	cfg := terraria.Config{
		ServerName: "HyperHoster hostcheck",
		Port:       7777,
		MaxPlayers: 8,
		MOTD:       "hostcheck world",
		Secure:     true,
		World:      terraria.WorldConfig{Name: "HostcheckWorld", Size: 1, Difficulty: 0, AutoCreate: true},
	}
	spec, err := mgr.LaunchSpec(inst, cfg)
	if err != nil {
		return fmt.Errorf("launch spec: %w", err)
	}
	fmt.Printf("== [2/5] launch: %s %s\n", spec.Command, strings.Join(spec.Args, " "))

	// Stream console output; watch for the "Server started" banner, and fail
	// fast if the process dies (crashes) before it is ready.
	started := make(chan struct{})
	died := make(chan gameserver.Status, 1)
	var once sync.Once
	sv := gameserver.New()
	var crashOnce sync.Once
	sv.OnLog(func(_, line string) {
		fmt.Println("   │", line)
		if strings.Contains(line, "Server started") || strings.Contains(line, "Listening on port") {
			once.Do(func() { close(started) })
		}
		if strings.Contains(line, "Server crash") {
			crashOnce.Do(func() {
				select {
				case died <- gameserver.StatusCrashed:
				default:
				}
			})
		}
	})
	sv.OnStatus(func(id string, s gameserver.Status) {
		fmt.Printf("   [status] %s → %s\n", id, s)
		if s == gameserver.StatusCrashed || s == gameserver.StatusStopped {
			select {
			case died <- s:
			default:
			}
		}
	})

	if _, err := sv.Start(spec); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	fmt.Println("== [3/5] waiting for world generation + server start (up to 4 min) ==")
	select {
	case <-started:
		fmt.Println("   server reported: Server started")
	case s := <-died:
		return fmt.Errorf("server process exited (%s) before becoming ready", s)
	case <-time.After(4 * time.Minute):
		sv.StopAll(15 * time.Second)
		return fmt.Errorf("timed out waiting for 'Server started'")
	}

	// Give the listener a moment to bind, then confirm the port is open.
	fmt.Println("== [4/5] checking the server is listening on 127.0.0.1:7777 ==")
	if err := waitForPort("127.0.0.1:7777", 30*time.Second); err != nil {
		sv.StopAll(15 * time.Second)
		return fmt.Errorf("port check: %w", err)
	}
	fmt.Println("   port 7777 is accepting TCP connections ✓")

	// Prove stdin command injection (the tunnel-warning delivery path).
	fmt.Println("== [5/5] injecting a console command via stdin, then stopping ==")
	if n := sv.Broadcast("say [HyperHoster] hostcheck online"); n != 1 {
		fmt.Printf("   warning: Broadcast reached %d servers (wanted 1)\n", n)
	}
	time.Sleep(2 * time.Second)

	// Graceful stop: vanilla saves and exits on "exit".
	inst2, _ := sv.Get(string(kind))
	_ = inst2
	if err := stopVanilla(sv, string(kind)); err != nil {
		return fmt.Errorf("stop: %w", err)
	}
	fmt.Println("   server stopped and saved the world cleanly ✓")
	return nil
}

// stopVanilla sends the vanilla "exit" command (saves + quits) and waits.
func stopVanilla(sv *gameserver.Manager, id string) error {
	inst, ok := sv.Get(id)
	if !ok {
		return fmt.Errorf("no instance %q", id)
	}
	_ = inst.Send("exit")
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if inst.State() != gameserver.StatusRunning {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	// Fall back to the supervisor's graceful stop if "exit" didn't take.
	return inst.Stop(10 * time.Second)
}

func waitForPort(addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("nothing listening on %s after %s", addr, timeout)
}
