package terraria

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"hyperhoster/pkg/steamcmd"
	"hyperhoster/pkg/workshop"
)

// ImportResult reports what an import did.
type ImportResult struct {
	Added   []string `json:"added"`   // internal names installed + enabled (incl. deps)
	Missing []string `json:"missing"` // dependency names that couldn't be satisfied
}

// importState carries the working set for one recursive import.
type importState struct {
	modsDir  string
	localIdx map[string]workshop.LocalMod // internalName -> local subscribed mod
	present  map[string]bool              // names already installed/enabled
	added    []string
	missing  []string
	onLog    func(string)
}

func (m *Manager) newImportState(inst ServerInstall, onLog func(string)) *importState {
	idx := map[string]workshop.LocalMod{}
	for _, lm := range workshop.ScanLocal() {
		idx[lm.InternalName] = lm
	}
	present := map[string]bool{}
	for _, e := range m.EnabledMods(inst) {
		present[e] = true
	}
	modsDir := ModsDir(inst)
	if entries, err := os.ReadDir(modsDir); err == nil {
		for _, e := range entries {
			if strings.EqualFold(filepath.Ext(e.Name()), ".tmod") {
				present[internalName(e.Name())] = true
			}
		}
	}
	return &importState{modsDir: modsDir, localIdx: idx, present: present, onLog: onLog}
}

// installTmod copies a .tmod into the server and recursively resolves the mods it
// depends on — pulling each dependency from the local Steam library when the user
// is subscribed to it, and recording the rest as missing.
func (st *importState) installTmod(srcTmod string) {
	name := internalName(srcTmod)
	if st.present[name] {
		return
	}
	if err := copyFile(srcTmod, filepath.Join(st.modsDir, name+".tmod")); err != nil {
		emit(st.onLog, "failed to install "+name+": "+err.Error())
		return
	}
	st.present[name] = true
	st.added = append(st.added, name)
	emit(st.onLog, "installed "+name)

	for _, dep := range TmodDependencies(srcTmod) {
		if st.present[dep] {
			continue
		}
		if lm, ok := st.localIdx[dep]; ok {
			emit(st.onLog, "  ↳ dependency "+dep+" (from Steam)")
			st.installTmod(lm.TmodPath) // recurse — deps of deps too
		} else if !containsStr(st.missing, dep) {
			st.missing = append(st.missing, dep)
			emit(st.onLog, "  ⚠ missing dependency "+dep+" — subscribe to it on Steam, then re-scan")
		}
	}
}

// ImportWorkshopMods downloads each Workshop mod via SteamCMD, installs it, and
// auto-resolves dependencies, enabling everything in enabled.json.
func (m *Manager) ImportWorkshopMods(ctx context.Context, inst ServerInstall, ids []string, onLog func(string)) (ImportResult, error) {
	if inst.Kind != TModLoader {
		return ImportResult{}, fmt.Errorf("terraria: mods only apply to tModLoader")
	}
	if m.steam == nil {
		return ImportResult{}, fmt.Errorf("terraria: SteamCMD not configured")
	}
	st := m.newImportState(inst, onLog)
	if err := os.MkdirAll(st.modsDir, 0o755); err != nil {
		return ImportResult{}, err
	}
	for _, id := range ids {
		emit(onLog, "downloading workshop item "+id+"…")
		dir, err := m.steam.DownloadWorkshopItem(ctx, steamcmd.TModLoaderServer.ID, id, nil)
		if err != nil {
			return ImportResult{Added: st.added, Missing: st.missing}, err
		}
		tmod := findTmodIn(dir)
		if tmod == "" {
			emit(onLog, "no .tmod inside "+id+" — skipping")
			continue
		}
		st.installTmod(tmod)
	}
	if err := m.AddEnabledMods(inst, st.added); err != nil {
		return ImportResult{Added: st.added, Missing: st.missing}, err
	}
	return ImportResult{Added: st.added, Missing: st.missing}, nil
}

// ImportLocalTmods copies subscribed .tmod files into the server and auto-resolves
// their dependencies from the local Steam library.
func (m *Manager) ImportLocalTmods(inst ServerInstall, tmodPaths []string, onLog func(string)) (ImportResult, error) {
	if inst.Kind != TModLoader {
		return ImportResult{}, fmt.Errorf("terraria: mods only apply to tModLoader")
	}
	st := m.newImportState(inst, onLog)
	if err := os.MkdirAll(st.modsDir, 0o755); err != nil {
		return ImportResult{}, err
	}
	for _, p := range tmodPaths {
		if strings.EqualFold(filepath.Ext(p), ".tmod") {
			st.installTmod(p)
		}
	}
	if err := m.AddEnabledMods(inst, st.added); err != nil {
		return ImportResult{Added: st.added, Missing: st.missing}, err
	}
	return ImportResult{Added: st.added, Missing: st.missing}, nil
}

// EnabledMods reads the current enabled-mod list from Mods/enabled.json.
func (m *Manager) EnabledMods(inst ServerInstall) []string {
	data, err := os.ReadFile(filepath.Join(ModsDir(inst), "enabled.json"))
	if err != nil {
		return []string{}
	}
	var mods []string
	if err := json.Unmarshal(data, &mods); err != nil {
		return []string{}
	}
	return mods
}

// AddEnabledMods merges names into enabled.json (deduped, order-stable).
func (m *Manager) AddEnabledMods(inst ServerInstall, names []string) error {
	set := map[string]bool{}
	merged := m.EnabledMods(inst)
	for _, n := range merged {
		set[n] = true
	}
	for _, n := range names {
		if n != "" && !set[n] {
			set[n] = true
			merged = append(merged, n)
		}
	}
	return WriteEnabledMods(inst, merged)
}

// findTmodIn returns the newest .tmod anywhere under dir (Workshop items nest it
// in a tModLoader-version subfolder).
func findTmodIn(dir string) string {
	var best string
	var bestMod int64
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".tmod") {
			return nil
		}
		if fi, e := d.Info(); e == nil && (best == "" || fi.ModTime().UnixNano() > bestMod) {
			best, bestMod = path, fi.ModTime().UnixNano()
		}
		return nil
	})
	return best
}

func internalName(tmodPath string) string {
	return strings.TrimSuffix(filepath.Base(tmodPath), ".tmod")
}

func containsStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
