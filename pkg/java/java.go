// Package java provides fully isolated OpenJDK runtimes for launching Minecraft
// servers. It never edits PATH, JAVA_HOME or any global system state: every JRE
// is downloaded from the Adoptium (Eclipse Temurin) API into
// ".hyperhoster/runtimes/java<major>" and referenced by absolute path.
package java

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hyperhoster/pkg/platform"
)

// Major identifies a supported OpenJDK feature release.
type Major int

const (
	JDK8  Major = 8
	JDK11 Major = 11
	JDK17 Major = 17
	JDK21 Major = 21
)

// ForMinecraft maps a Minecraft version onto the JDK it needs, following the
// blueprint's version matrix:
//
//	< 1.17        -> JDK 8/11 (we standardise on 11, a superset that runs 8-era jars)
//	1.17 – 1.19   -> JDK 17
//	>= 1.20       -> JDK 21
func ForMinecraft(mcVersion string) Major {
	major, minor := parseMinor(mcVersion)
	switch {
	case major != 1: // future-proofing for a hypothetical MC 2.x
		return JDK21
	case minor >= 20:
		return JDK21
	case minor >= 17:
		return JDK17
	default:
		return JDK11
	}
}

// parseMinor extracts the (major, minor) pair from a version like "1.20.4".
// Unparseable input falls back to a modern runtime rather than erroring.
func parseMinor(v string) (int, int) {
	parts := strings.Split(strings.TrimSpace(v), ".")
	major, minor := 1, 20
	if len(parts) >= 1 {
		if n, err := atoi(parts[0]); err == nil {
			major = n
		}
	}
	if len(parts) >= 2 {
		if n, err := atoi(parts[1]); err == nil {
			minor = n
		}
	}
	return major, minor
}

func atoi(s string) (int, error) {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number: %q", s)
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

// Manager owns the isolated Java runtimes.
type Manager struct{}

// New constructs the Java runtime manager.
func New() *Manager { return &Manager{} }

// runtimeDir is the isolated install directory for a given JDK major version.
func runtimeDir(major Major) (string, error) {
	return platform.RuntimesDir(fmt.Sprintf("java%d", int(major)))
}

// binaryPath returns where the "java" executable is expected within an
// extracted Temurin bundle. The layout differs on macOS, where the JRE lives
// under "Contents/Home".
func binaryPath(installDir string, major Major) string {
	exe := platform.ExeName("java")
	if platform.Current() == platform.MacOS {
		return filepath.Join(installDir, "Contents", "Home", "bin", exe)
	}
	return filepath.Join(installDir, "bin", exe)
}

// Installed reports whether an isolated runtime for the given version already
// has a usable java binary on disk.
func (m *Manager) Installed(major Major) (bool, string) {
	dir, err := runtimeDir(major)
	if err != nil {
		return false, ""
	}
	if bin := findJavaBinary(dir, major); bin != "" {
		return true, bin
	}
	return false, ""
}

// EnsureRuntime guarantees an isolated JDK of the requested major version and
// returns the absolute path to its "java" binary — ready to hand straight to
// the gameserver launcher.
func (m *Manager) EnsureRuntime(ctx context.Context, major Major) (string, error) {
	if ok, bin := m.Installed(major); ok {
		return bin, nil
	}

	dir, err := runtimeDir(major)
	if err != nil {
		return "", err
	}

	asset, err := resolveAdoptium(ctx, major)
	if err != nil {
		return "", fmt.Errorf("java%d: %w", int(major), err)
	}

	archive := filepath.Join(dir, asset.Name)
	if err := platform.Download(ctx, asset.URL, archive); err != nil {
		return "", fmt.Errorf("java%d: %w", int(major), err)
	}
	defer os.Remove(archive)

	if err := platform.Extract(archive, dir); err != nil {
		return "", fmt.Errorf("java%d: extract: %w", int(major), err)
	}

	bin := findJavaBinary(dir, major)
	if bin == "" {
		return "", fmt.Errorf("java%d: java binary not found after extract in %s", int(major), dir)
	}
	if platform.Current() != platform.Windows {
		_ = os.Chmod(bin, 0o755)
	}
	return bin, nil
}

// EnsureForMinecraft is the convenience path used by the Minecraft provisioner:
// map the MC version to a JDK, ensure it, return the absolute java path.
func (m *Manager) EnsureForMinecraft(ctx context.Context, mcVersion string) (string, error) {
	return m.EnsureRuntime(ctx, ForMinecraft(mcVersion))
}

// findJavaBinary searches for the java executable. Temurin archives unpack into
// a single versioned sub-directory (e.g. "jdk-21.0.2+13"), so we probe the
// direct layout first, then scan one level down.
func findJavaBinary(dir string, major Major) string {
	if direct := binaryPath(dir, major); platform.Exists(direct) {
		return direct
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if bin := binaryPath(filepath.Join(dir, e.Name()), major); platform.Exists(bin) {
			return bin
		}
	}
	return ""
}
