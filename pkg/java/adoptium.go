package java

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"hyperhoster/pkg/platform"
)

// adoptiumBase is the public Eclipse Temurin (Adoptium) v3 assets API. It
// resolves the correct JRE binary for an OS/arch/feature-version triple without
// requiring an account or API key.
const adoptiumBase = "https://api.adoptium.net/v3/assets/latest"

// asset is the resolved download we hand back to EnsureRuntime.
type asset struct {
	Name string // local filename to save as
	URL  string // direct binary download link
}

// adoptiumImageType maps our platform to the archive format Adoptium serves,
// which also drives the local filename extension Extract keys off.
func adoptiumOSArch() (osName, arch, ext string, err error) {
	switch platform.CurrentArch() {
	case platform.ARM64:
		arch = "aarch64"
	default:
		arch = "x64"
	}
	switch platform.Current() {
	case platform.Windows:
		return "windows", arch, "zip", nil
	case platform.MacOS:
		return "mac", arch, "tar.gz", nil
	case platform.Linux:
		return "linux", arch, "tar.gz", nil
	default:
		return "", "", "", fmt.Errorf("no Adoptium build for this OS")
	}
}

// adoptiumRelease is the subset of the API response we consume.
type adoptiumRelease struct {
	Binary struct {
		Package struct {
			Name string `json:"name"`
			Link string `json:"link"`
		} `json:"package"`
	} `json:"binary"`
}

// resolveAdoptium queries the API for the latest GA JRE of the requested major
// version for the current OS/arch and returns its download asset.
func resolveAdoptium(ctx context.Context, major Major) (asset, error) {
	osName, arch, ext, err := adoptiumOSArch()
	if err != nil {
		return asset{}, err
	}

	// image_type=jre keeps the download small — a server never needs the JDK
	// compiler tools. os/architecture pin the native build.
	url := fmt.Sprintf(
		"%s/%d/hotspot?architecture=%s&image_type=jre&os=%s&vendor=eclipse",
		adoptiumBase, int(major), arch, osName,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return asset{}, err
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return asset{}, fmt.Errorf("query Adoptium: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return asset{}, fmt.Errorf("Adoptium API returned %s", resp.Status)
	}

	var releases []adoptiumRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return asset{}, fmt.Errorf("decode Adoptium response: %w", err)
	}
	if len(releases) == 0 || releases[0].Binary.Package.Link == "" {
		return asset{}, fmt.Errorf("no JRE %d build for %s/%s", int(major), osName, arch)
	}

	name := releases[0].Binary.Package.Name
	if name == "" {
		name = fmt.Sprintf("temurin-%d.%s", int(major), ext)
	}
	return asset{Name: name, URL: releases[0].Binary.Package.Link}, nil
}
