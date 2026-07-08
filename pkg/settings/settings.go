// Package settings persists small user preferences (like the optional Steam Web
// API key used for the in-app Workshop search) to ~/.hyperhoster/settings.json.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hyperhoster/pkg/platform"
)

// Settings is the persisted preference set.
type Settings struct {
	SteamAPIKey string `json:"steamApiKey"`
}

func file() (string, error) {
	root, err := platform.SubDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "settings.json"), nil
}

// Load reads settings, returning zero values if none exist yet.
func Load() Settings {
	var s Settings
	path, err := file()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s)
	return s
}

// Save writes settings to disk (0600 — it may hold an API key).
func Save(s Settings) error {
	path, err := file()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
