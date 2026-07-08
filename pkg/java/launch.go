package java

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MemoryOpts controls the JVM heap for a server. Zero values fall back to the
// blueprint's defaults (Xms 1G / Xmx 4G).
type MemoryOpts struct {
	MinMB int
	MaxMB int
}

func (m MemoryOpts) normalize() MemoryOpts {
	if m.MinMB <= 0 {
		m.MinMB = 1024
	}
	if m.MaxMB <= 0 {
		m.MaxMB = 4096
	}
	if m.MaxMB < m.MinMB {
		m.MaxMB = m.MinMB
	}
	return m
}

// LaunchPlan is a ready-to-run invocation for a Minecraft server, expressed with
// absolute paths and a process-scoped environment. Handing this to the
// gameserver supervisor launches the jar under the isolated runtime — e.g.:
//
//	<home>/.hyperhoster/runtimes/java21/.../bin/java -Xms1G -Xmx4G -jar server.jar nogui
//
// Command/Env never depend on a system Java, PATH, or JAVA_HOME.
type LaunchPlan struct {
	Command string   `json:"command"` // absolute path to the isolated java binary
	Args    []string `json:"args"`
	Env     []string `json:"env"`     // child-process environment only
	WorkDir string   `json:"workDir"` // sandboxed server directory
}

// MinecraftLaunchPlan builds the invocation for running serverJar inside
// serverDir with the given verified runtime and heap settings.
func MinecraftLaunchPlan(rt Runtime, serverDir, serverJar string, mem MemoryOpts) LaunchPlan {
	mem = mem.normalize()
	return LaunchPlan{
		Command: rt.JavaPath,
		Args: []string{
			fmt.Sprintf("-Xms%dM", mem.MinMB),
			fmt.Sprintf("-Xmx%dM", mem.MaxMB),
			"-jar", serverJar,
			"nogui",
		},
		Env:     IsolatedEnv(rt),
		WorkDir: serverDir,
	}
}

// IsolatedEnv returns the environment for a child JVM. It inherits the current
// environment but *overrides* JAVA_HOME and prepends the isolated bin directory
// to PATH so this runtime — and only this runtime — is used. Nothing is written
// back to the OS: these values live for the lifetime of the child process only,
// satisfying the "no global install / no env edits" policy.
func IsolatedEnv(rt Runtime) []string {
	javaHome := javaHomeFor(rt.JavaPath)
	binDir := filepath.Dir(rt.JavaPath)

	env := os.Environ()
	out := make([]string, 0, len(env)+2)
	for _, kv := range env {
		key, val, _ := strings.Cut(kv, "=")
		// Drop any inherited JAVA_HOME / JRE_HOME so the isolated one wins.
		if strings.EqualFold(key, "JAVA_HOME") || strings.EqualFold(key, "JRE_HOME") {
			continue
		}
		// Prepend our bin to PATH (case-insensitive key: "Path" on Windows).
		if strings.EqualFold(key, "PATH") {
			out = append(out, key+"="+binDir+string(os.PathListSeparator)+val)
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "JAVA_HOME="+javaHome)
	return out
}

// javaHomeFor derives JAVA_HOME (the directory containing "bin/") from an
// absolute java binary path, e.g. ".../jdk-21/bin/java" -> ".../jdk-21".
func javaHomeFor(javaPath string) string {
	return filepath.Dir(filepath.Dir(javaPath))
}
