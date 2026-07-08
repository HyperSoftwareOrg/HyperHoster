package workshop

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// LocalMod is a tModLoader mod already subscribed/downloaded in the user's local
// Steam install, discovered by scanning the Workshop content folder.
type LocalMod struct {
	ID           string `json:"id"`           // workshop id (folder name)
	InternalName string `json:"internalName"` // .tmod filename without extension
	TmodPath     string `json:"tmodPath"`     // absolute path to the .tmod file
}

// ScanLocal finds tModLoader mods in every detected Steam library's Workshop
// content folder (steamapps/workshop/content/1281930). Pure filesystem — no
// network, no Steam login. Titles can be enriched later via Client.Details.
func ScanLocal() []LocalMod {
	seen := map[string]bool{}
	var out []LocalMod
	for _, lib := range steamLibraries() {
		content := filepath.Join(lib, "steamapps", "workshop", "content", TModLoaderAppID)
		entries, err := os.ReadDir(content)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || seen[e.Name()] {
				continue
			}
			if tmod := findTmod(filepath.Join(content, e.Name())); tmod != "" {
				seen[e.Name()] = true
				out = append(out, LocalMod{
					ID:           e.Name(),
					InternalName: strings.TrimSuffix(filepath.Base(tmod), ".tmod"),
					TmodPath:     tmod,
				})
			}
		}
	}
	return out
}

// findTmod returns the newest .tmod under dir (Workshop items nest the .tmod in
// a tModLoader-version subfolder, e.g. <id>/2022.9/Mod.tmod).
func findTmod(dir string) string {
	var best string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".tmod") {
			if best == "" || newer(path, best) {
				best = path
			}
		}
		return nil
	})
	return best
}

func newer(a, b string) bool {
	ai, err1 := os.Stat(a)
	bi, err2 := os.Stat(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return ai.ModTime().After(bi.ModTime())
}

// libPathRe extracts "path" entries from a libraryfolders.vdf.
var libPathRe = regexp.MustCompile(`"path"\s+"([^"]+)"`)

// parseLibraryFolders returns extra Steam library roots declared in
// libraryfolders.vdf (games/workshop can live on other drives).
func parseLibraryFolders(steamRoot string) []string {
	data, err := os.ReadFile(filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf"))
	if err != nil {
		return nil
	}
	var libs []string
	for _, m := range libPathRe.FindAllStringSubmatch(string(data), -1) {
		libs = append(libs, filepath.Clean(strings.ReplaceAll(m[1], `\\`, `\`)))
	}
	return libs
}

// steamLibraries returns every Steam library root to scan: the main install plus
// any declared in libraryfolders.vdf. steamRoots() is platform-specific.
func steamLibraries() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		c := filepath.Clean(p)
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	for _, root := range steamRoots() {
		add(root)
		for _, lib := range parseLibraryFolders(root) {
			add(lib)
		}
	}
	return out
}
