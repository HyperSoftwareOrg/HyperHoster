//go:build windows

package workshop

import "golang.org/x/sys/windows/registry"

// steamRoots resolves the Steam install directory from the registry.
func steamRoots() []string {
	var roots []string
	for _, k := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, path := range []string{`Software\Valve\Steam`, `Software\WOW6432Node\Valve\Steam`} {
			key, err := registry.OpenKey(k, path, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			for _, name := range []string{"SteamPath", "InstallPath"} {
				if v, _, err := key.GetStringValue(name); err == nil && v != "" {
					roots = append(roots, v)
				}
			}
			key.Close()
		}
	}
	return roots
}
