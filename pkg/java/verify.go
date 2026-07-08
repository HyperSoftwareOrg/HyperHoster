package java

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"hyperhoster/pkg/platform"
)

// Runtime is a fully resolved, verified isolated JDK: which feature release it
// is, the absolute path to its "java" binary, and the version string the binary
// itself reported. It carries everything the launcher needs — no lookups, no
// global state.
type Runtime struct {
	Major    Major  `json:"major"`
	JavaPath string `json:"javaPath"`
	Version  string `json:"version"`
}

// Verify runs "<javaPath> -version" and returns the reported version string.
// This is the difference between "a file exists on disk" and "a working JRE":
// a truncated download or an arch mismatch is caught here rather than at server
// launch. The binary prints its version banner to stderr, so we capture both.
func Verify(ctx context.Context, javaPath string) (string, error) {
	if !platform.Exists(javaPath) {
		return "", fmt.Errorf("java: binary missing at %s", javaPath)
	}
	cmd := exec.CommandContext(ctx, javaPath, "-version")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	platform.HideWindow(cmd)

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("java: %s -version failed: %w", javaPath, err)
	}
	return firstLine(buf.String()), nil
}

// Provision guarantees an isolated JDK of the requested major version AND proves
// it runs, returning the verified Runtime. This is the entry point the rest of
// the app should call — it never returns a path that has not been exercised.
func (m *Manager) Provision(ctx context.Context, major Major) (Runtime, error) {
	javaPath, err := m.EnsureRuntime(ctx, major)
	if err != nil {
		return Runtime{}, err
	}
	version, err := Verify(ctx, javaPath)
	if err != nil {
		return Runtime{}, err
	}
	return Runtime{Major: major, JavaPath: javaPath, Version: version}, nil
}

// ProvisionForMinecraft maps a Minecraft version onto the correct JDK (17 or 21
// for modern builds), provisions it, and returns the verified Runtime.
func (m *Manager) ProvisionForMinecraft(ctx context.Context, mcVersion string) (Runtime, error) {
	return m.Provision(ctx, ForMinecraft(mcVersion))
}

// firstLine trims the banner down to a single readable line for the UI.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
