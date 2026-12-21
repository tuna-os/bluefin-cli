package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// An image-based system ships the binary with a fixed, ancient mtime, so a
// cache from the previous release always looks newer than the binary. The
// version stamp is what retires it.
func TestInitCacheIsKeyedOnVersion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	saved := Version
	t.Cleanup(func() { Version = saved })

	Version = "1.0.0"
	saveInitCache("bash", "echo old\n")
	path, err := getInitCachePath("bash")
	if err != nil {
		t.Fatal(err)
	}
	// Push the cache well past the test binary's mtime, as a stale cache on a
	// bootc system is.
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}

	got, ok := loadInitCache("bash")
	if !ok || got != "echo old\n" {
		t.Fatalf("same release: loadInitCache() = %q, %v; want the cached script", got, ok)
	}

	Version = "1.0.1"
	if got, ok := loadInitCache("bash"); ok {
		t.Fatalf("new release: loadInitCache() = %q, served a cache written by 1.0.0", got)
	}
}

// Caches written before the stamp existed have no header and must regenerate.
func TestInitCacheWithoutHeaderIsStale(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	path, err := getInitCachePath("zsh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("echo legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	if got, ok := loadInitCache("zsh"); ok {
		t.Fatalf("loadInitCache() = %q, served a cache with no release stamp", got)
	}
}

func TestInitServesWarmCacheWithoutOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	const cachedScript = "echo cached\n"
	saveInitCache("bash", cachedScript)
	path, err := getInitCachePath("bash")
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}

	got, err := Init("bash", DefaultConfig("bash"))
	if err != nil {
		t.Fatal(err)
	}
	if got != cachedScript {
		t.Errorf("Init() = %q, want warm cached script %q", got, cachedScript)
	}
}

func TestInitWithOverridesPreservesMotdOverrideAndConfig(t *testing.T) {
	config := setupInitWithOverridesTest(t)
	config.SetEnabled("Glow", false)
	config.SetEnabled("Motd", false)
	if err := SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	configPath, err := getConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}

	got, err := InitWithOverrides("bash", config, map[string]bool{"motd": false})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "export BLUEFIN_SHELL_ENABLE_MOTD=0") {
		t.Errorf("InitWithOverrides() did not preserve the MOTD override:\n%s", got)
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("InitWithOverrides() changed shell config:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestInitWithOverridesPreservesGlowOverride(t *testing.T) {
	config := setupInitWithOverridesTest(t)
	config.SetEnabled("Glow", false)
	config.SetEnabled("Motd", true)

	got, err := InitWithOverrides("bash", config, map[string]bool{"glow": false})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "export BLUEFIN_SHELL_ENABLE_GLOW=0") {
		t.Errorf("InitWithOverrides() did not preserve the Glow override:\n%s", got)
	}
	if !strings.Contains(got, "export BLUEFIN_SHELL_ENABLE_MOTD=0") {
		t.Errorf("InitWithOverrides() did not disable MOTD without Glow:\n%s", got)
	}
}

func setupInitWithOverridesTest(t *testing.T) *Config {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOMEBREW_PREFIX", "")
	path := t.TempDir()
	t.Setenv("PATH", path)
	if err := os.WriteFile(filepath.Join(path, "glow"), nil, 0o755); err != nil {
		t.Fatal(err)
	}

	config := DefaultConfig("bash")
	for _, tool := range Tools {
		config.SetEnabled(tool.Name, false)
	}
	return config
}
