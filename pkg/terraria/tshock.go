package terraria

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hyperhoster/pkg/platform"
)

const tshockLatestAPI = "https://api.github.com/repos/Pryaxis/TShock/releases/latest"

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type ghRelease struct {
	Tag    string    `json:"tag_name"`
	Assets []ghAsset `json:"assets"`
}

// osToken / archToken map our platform onto the substrings TShock uses in its
// per-OS release asset names (e.g. "TShock-5.2-...-linux-x64-Release.zip").
func osToken(os platform.OS) string {
	switch os {
	case platform.Windows:
		return "win"
	case platform.MacOS:
		return "osx"
	default:
		return "linux"
	}
}

func archToken(arch platform.Arch) string {
	if arch == platform.ARM64 {
		return "arm64"
	}
	return "x64"
}

// selectTShockAsset chooses the release asset for an os/arch. It prefers an
// exact os+arch match, then falls back to os+x64 (Windows ships x64 only, which
// runs under emulation on Windows-on-ARM). Pure function — unit-tested.
func selectTShockAsset(assets []ghAsset, os platform.OS, arch platform.Arch) (ghAsset, bool) {
	ot, at := osToken(os), archToken(arch)
	var exact, fallback *ghAsset
	for i := range assets {
		n := strings.ToLower(assets[i].Name)
		if !strings.HasSuffix(n, ".zip") || !strings.Contains(n, ot) {
			continue
		}
		if strings.Contains(n, at) {
			exact = &assets[i]
			break
		}
		if strings.Contains(n, "x64") {
			fallback = &assets[i]
		}
	}
	switch {
	case exact != nil:
		return *exact, true
	case fallback != nil:
		return *fallback, true
	default:
		return ghAsset{}, false
	}
}

// provisionTShock fetches the latest TShock release and unpacks the OS/arch build.
func (m *Manager) provisionTShock(ctx context.Context, dir string) (ServerInstall, error) {
	rel, err := latestTShockRelease(ctx)
	if err != nil {
		return ServerInstall{}, err
	}
	asset, ok := selectTShockAsset(rel.Assets, platform.Current(), platform.CurrentArch())
	if !ok {
		return ServerInstall{}, fmt.Errorf("terraria tshock: no release asset for %s/%s in %s",
			platform.Current(), platform.CurrentArch(), rel.Tag)
	}

	inst := ServerInstall{Kind: TShock, Dir: dir, Version: rel.Tag}
	if _, err := tshockBinary(dir); err == nil {
		return inst, nil // already installed
	}

	archive := filepath.Join(dir, "tshock.zip")
	if err := platform.Download(ctx, asset.URL, archive); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria tshock: %w", err)
	}
	defer os.Remove(archive)

	if err := platform.Extract(archive, dir); err != nil {
		return ServerInstall{}, fmt.Errorf("terraria tshock: extract: %w", err)
	}
	bin, err := tshockBinary(dir)
	if err != nil {
		return ServerInstall{}, err
	}
	if platform.Current() != platform.Windows {
		_ = os.Chmod(bin, 0o755)
	}
	return inst, nil
}

func latestTShockRelease(ctx context.Context) (ghRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tshockLatestAPI, nil)
	if err != nil {
		return ghRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "HyperHoster/0.1")

	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return ghRelease{}, fmt.Errorf("terraria tshock: GitHub API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ghRelease{}, fmt.Errorf("terraria tshock: GitHub API returned %s", resp.Status)
	}
	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return ghRelease{}, fmt.Errorf("terraria tshock: decode release: %w", err)
	}
	return rel, nil
}

// tshockBinary finds the self-contained TShock server executable, probing the
// install root and one level down (the zip may nest a folder).
func tshockBinary(dir string) (string, error) {
	name := platform.ExeName("TShock.Server")
	candidates := []string{filepath.Join(dir, name)}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				candidates = append(candidates, filepath.Join(dir, e.Name(), name))
			}
		}
	}
	for _, c := range candidates {
		if platform.Exists(c) {
			return c, nil
		}
	}
	return "", fmt.Errorf("terraria tshock: %q not found under %s", name, dir)
}
