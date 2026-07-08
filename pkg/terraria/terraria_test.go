package terraria

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hyperhoster/pkg/platform"
)

func TestBuildNumber(t *testing.T) {
	cases := map[string]string{
		"1.4.4.9": "1449",
		"1.4.4":   "144",
		"1.4.5.6": "1456",
		"":        "1456", // default (current version)
	}
	for in, want := range cases {
		if got := buildNumber(in); got != want {
			t.Errorf("buildNumber(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestVanillaURL(t *testing.T) {
	got := vanillaURL("1.4.4.9")
	want := "https://terraria.org/api/download/pc-dedicated-server/terraria-server-1449.zip"
	if got != want {
		t.Fatalf("vanillaURL = %q, want %q", got, want)
	}
}

// TestVanillaBinaryResolution fakes the zip's extracted layout and checks we
// resolve the correct OS binary.
func TestVanillaBinaryResolution(t *testing.T) {
	dir := t.TempDir()
	sub, _ := osSubdir()
	binName, _ := osBinary()
	full := filepath.Join(dir, "1449", sub, binName)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}

	inst := ServerInstall{Kind: Vanilla, Dir: dir, Version: "1.4.4.9"}
	got, err := vanillaBinary(inst)
	if err != nil {
		t.Fatalf("vanillaBinary: %v", err)
	}
	if got != full {
		t.Fatalf("vanillaBinary = %q, want %q", got, full)
	}
}

// TestLaunchSpecVanilla verifies the end-to-end spec build: config written,
// correct binary, "-config" arg, sandboxed workdir.
func TestLaunchSpecVanilla(t *testing.T) {
	dir := t.TempDir()
	sub, _ := osSubdir()
	binName, _ := osBinary()
	bin := filepath.Join(dir, "1449", sub, binName)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(bin, []byte("fake"), 0o755)

	m := New(nil)
	inst := ServerInstall{Kind: Vanilla, Dir: dir, Version: "1.4.4.9"}
	spec, err := m.LaunchSpec(inst, Config{ServerName: "Test", World: WorldConfig{Name: "Alpha", AutoCreate: true, Size: 3, Difficulty: 1}})
	if err != nil {
		t.Fatalf("LaunchSpec: %v", err)
	}
	if spec.Command != bin {
		t.Fatalf("Command = %q, want %q", spec.Command, bin)
	}
	if spec.Args[0] != "-config" || !strings.Contains(strings.Join(spec.Args, " "), "-savedirectory") {
		t.Fatalf("Args = %v, want -config + -savedirectory", spec.Args)
	}
	if spec.WorkDir != dir {
		t.Fatalf("WorkDir = %q, want %q", spec.WorkDir, dir)
	}

	// serverconfig.txt must exist and carry the world settings.
	cfg, err := os.ReadFile(spec.Args[1])
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	s := string(cfg)
	for _, want := range []string{"worldname=Alpha", "autocreate=3", "difficulty=1", "port=7777", "maxplayers=8"} {
		if !strings.Contains(s, want) {
			t.Errorf("serverconfig missing %q\n---\n%s", want, s)
		}
	}
}

func TestSelectTShockAsset(t *testing.T) {
	assets := []ghAsset{
		{Name: "TShock-5.2-for-Terraria-1.4.4.9-linux-x64-Release.zip"},
		{Name: "TShock-5.2-for-Terraria-1.4.4.9-linux-arm64-Release.zip"},
		{Name: "TShock-5.2-for-Terraria-1.4.4.9-win-x64-Release.zip"},
		{Name: "TShock-5.2-for-Terraria-1.4.4.9-osx-x64-Release.zip"},
		{Name: "TShock-5.2-for-Terraria-1.4.4.9-osx-arm64-Release.zip"},
	}
	cases := []struct {
		os   platform.OS
		arch platform.Arch
		want string
	}{
		{platform.Linux, platform.ARM64, "linux-arm64"},
		{platform.Linux, platform.AMD64, "linux-x64"},
		{platform.MacOS, platform.ARM64, "osx-arm64"},
		{platform.Windows, platform.ARM64, "win-x64"}, // no win-arm64 → x64 fallback
		{platform.Windows, platform.AMD64, "win-x64"},
	}
	for _, c := range cases {
		got, ok := selectTShockAsset(assets, c.os, c.arch)
		if !ok {
			t.Errorf("no asset for %s/%s", c.os, c.arch)
			continue
		}
		if !strings.Contains(strings.ToLower(got.Name), c.want) {
			t.Errorf("%s/%s → %q, want it to contain %q", c.os, c.arch, got.Name, c.want)
		}
	}
}

func TestComposeSeed(t *testing.T) {
	// getfixedboi supersedes everything.
	if got := ComposeSeed(WorldConfig{SecretSeeds: []string{"worthy", "getfixedboi"}, Seed: "abc"}); got != "get fixed boi" {
		t.Fatalf("getfixedboi should win, got %q", got)
	}
	// Multiple secret seeds combine, with the free-text seed appended.
	got := ComposeSeed(WorldConfig{SecretSeeds: []string{"worthy", "bees"}, Seed: "hello"})
	for _, want := range []string{"for the worthy", "not the bees", "hello"} {
		if !strings.Contains(got, want) {
			t.Fatalf("composed seed %q missing %q", got, want)
		}
	}
	// Plain custom seed passes through.
	if got := ComposeSeed(WorldConfig{Seed: "myseed"}); got != "myseed" {
		t.Fatalf("plain seed = %q, want myseed", got)
	}
	// Empty stays empty.
	if got := ComposeSeed(WorldConfig{}); got != "" {
		t.Fatalf("empty world seed = %q, want empty", got)
	}
}

func TestConfigWritesComposedSeedAndBanlist(t *testing.T) {
	dir := t.TempDir()
	worlds := filepath.Join(dir, "Worlds")
	os.MkdirAll(worlds, 0o755)
	path := filepath.Join(dir, "serverconfig.txt")
	cfg := Config{World: WorldConfig{Name: "W", AutoCreate: true, Size: 2, SecretSeeds: []string{"drunk"}}}
	if err := writeServerConfig(path, worlds, cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	s := string(b)
	if !strings.Contains(s, "seed=05162020") {
		t.Errorf("drunk secret seed not written:\n%s", s)
	}
	if !strings.Contains(s, "banlist=") {
		t.Errorf("banlist not written:\n%s", s)
	}
}

func TestSanitizeWorldName(t *testing.T) {
	if got := sanitize("my/evil:world"); strings.ContainsAny(got, `/\:`) {
		t.Fatalf("sanitize left path chars: %q", got)
	}
	if got := sanitize("   "); got != "World" {
		t.Fatalf("sanitize(blank) = %q, want World", got)
	}
}
