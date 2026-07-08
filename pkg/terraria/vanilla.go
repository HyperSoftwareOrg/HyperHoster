package terraria

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hyperhoster/pkg/platform"
)

// DefaultVanillaVersion is the current build. terraria.org has no clean "latest"
// API, so the version is configurable and defaults to this. Keep it matched to
// the live game version (1.4.5.6 = build 1456) — an older server build can
// misbehave on current systems.
const DefaultVanillaVersion = "1.4.5.6"

// buildNumber turns a dotted version into terraria.org's build token:
// "1.4.4.9" -> "1449". This token names both the download and the top-level
// folder inside the zip.
func buildNumber(version string) string {
	if version == "" {
		version = DefaultVanillaVersion
	}
	return strings.ReplaceAll(strings.TrimSpace(version), ".", "")
}

// vanillaURL is the official dedicated-server download for a build.
func vanillaURL(version string) string {
	return fmt.Sprintf("https://terraria.org/api/download/pc-dedicated-server/terraria-server-%s.zip", buildNumber(version))
}

// osSubdir / osBinary select the platform folder + executable inside the zip,
// which unpacks as <build>/{Windows,Linux,Mac}/<binary>.
func osSubdir() (string, error) {
	switch platform.Current() {
	case platform.Windows:
		return "Windows", nil
	case platform.Linux:
		return "Linux", nil
	case platform.MacOS:
		return "Mac", nil
	default:
		return "", fmt.Errorf("terraria: unsupported OS for vanilla server")
	}
}

func osBinary() (string, error) {
	switch platform.Current() {
	case platform.Windows:
		return "TerrariaServer.exe", nil
	case platform.Linux:
		return "TerrariaServer.bin.x86_64", nil
	case platform.MacOS:
		return "TerrariaServer.bin.osx", nil
	default:
		return "", fmt.Errorf("terraria: unsupported OS for vanilla server")
	}
}

// provisionVanilla downloads and unpacks the official dedicated server.
func (m *Manager) provisionVanilla(ctx context.Context, dir, version string) (ServerInstall, error) {
	if version == "" {
		version = DefaultVanillaVersion
	}
	inst := ServerInstall{Kind: Vanilla, Dir: dir, Version: version}

	// Already installed? Skip the download.
	if _, err := vanillaBinary(inst); err == nil {
		return inst, nil
	}

	archive := filepath.Join(dir, "terraria-server.zip")
	if err := platform.Download(ctx, vanillaURL(version), archive); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria vanilla: %w", err)
	}
	defer os.Remove(archive)

	if err := platform.Extract(archive, dir); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria vanilla: extract: %w", err)
	}

	bin, err := vanillaBinary(inst)
	if err != nil {
		return ServerInstall{}, err
	}
	if platform.Current() != platform.Windows {
		_ = os.Chmod(bin, 0o755)
	}
	return inst, nil
}

// vanillaDetect finds an already-installed vanilla server without knowing the
// version up front: it looks for the build-numbered folder holding the OS
// binary and reports that folder name as the version.
func vanillaDetect(dir string) (ServerInstall, bool) {
	sub, err := osSubdir()
	if err != nil {
		return ServerInstall{}, false
	}
	bin, err := osBinary()
	if err != nil {
		return ServerInstall{}, false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ServerInstall{}, false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if platform.Exists(filepath.Join(dir, e.Name(), sub, bin)) {
			return ServerInstall{Kind: Vanilla, Dir: dir, Version: e.Name()}, true
		}
	}
	if platform.Exists(filepath.Join(dir, sub, bin)) {
		return ServerInstall{Kind: Vanilla, Dir: dir, Version: "installed"}, true
	}
	return ServerInstall{}, false
}

// vanillaBinary resolves the absolute server binary for an install, probing both
// the versioned-folder layout (<build>/<os>/<bin>) and a flattened one.
func vanillaBinary(inst ServerInstall) (string, error) {
	sub, err := osSubdir()
	if err != nil {
		return "", err
	}
	bin, err := osBinary()
	if err != nil {
		return "", err
	}

	candidates := []string{
		filepath.Join(inst.Dir, buildNumber(inst.Version), sub, bin),
		filepath.Join(inst.Dir, sub, bin),
		filepath.Join(inst.Dir, bin),
	}
	for _, c := range candidates {
		if platform.Exists(c) {
			return c, nil
		}
	}
	return "", fmt.Errorf("terraria vanilla: server binary %q not found under %s", bin, inst.Dir)
}
