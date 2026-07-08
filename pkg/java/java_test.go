package java

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestForMinecraftMatrix locks in the blueprint's version matrix.
func TestForMinecraftMatrix(t *testing.T) {
	cases := map[string]Major{
		"1.8.9":  JDK11,
		"1.16.5": JDK11,
		"1.17":   JDK17,
		"1.18.2": JDK17,
		"1.19.4": JDK17,
		"1.20":   JDK21,
		"1.20.4": JDK21,
		"1.21":   JDK21,
	}
	for v, want := range cases {
		if got := ForMinecraft(v); got != want {
			t.Errorf("ForMinecraft(%q) = %d, want %d", v, got, want)
		}
	}
}

// TestLaunchPlanIsolation verifies the launch invocation uses the absolute java
// path, the default heap, and a process-scoped env that isolates JAVA_HOME to
// the runtime — never touching global state.
func TestLaunchPlanIsolation(t *testing.T) {
	javaPath := filepath.Join("root", ".hyperhoster", "runtimes", "java21", "jdk-21", "bin", "java")
	rt := Runtime{Major: JDK21, JavaPath: javaPath, Version: `openjdk version "21"`}

	p := MinecraftLaunchPlan(rt, "serverDir", "server.jar", MemoryOpts{})
	if p.Command != javaPath {
		t.Fatalf("Command = %q, want the absolute java path", p.Command)
	}
	joined := strings.Join(p.Args, " ")
	if !strings.Contains(joined, "-Xms1024M") || !strings.Contains(joined, "-Xmx4096M") {
		t.Fatalf("default heap flags missing: %v", p.Args)
	}
	if p.Args[len(p.Args)-1] != "nogui" || !contains(p.Args, "-jar") || !contains(p.Args, "server.jar") {
		t.Fatalf("unexpected launch args: %v", p.Args)
	}

	var javaHome, pathEntry string
	for _, kv := range p.Env {
		if strings.HasPrefix(kv, "JAVA_HOME=") {
			javaHome = strings.TrimPrefix(kv, "JAVA_HOME=")
		}
		if strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			pathEntry = kv
		}
	}
	// JAVA_HOME must be the dir that contains bin/ (…/jdk-21), not the OS one.
	wantHome := filepath.Join("root", ".hyperhoster", "runtimes", "java21", "jdk-21")
	if javaHome != wantHome {
		t.Fatalf("JAVA_HOME = %q, want %q", javaHome, wantHome)
	}
	// Our bin dir must be prepended to PATH so the isolated java wins.
	binDir := filepath.Dir(javaPath)
	if pathEntry != "" && !strings.Contains(pathEntry, binDir) {
		t.Fatalf("PATH does not prepend isolated bin %q: %q", binDir, pathEntry)
	}
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
