package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConfigData(t *testing.T) {
	// Setup temp home. HOME must be sandboxed too: state files that do not
	// exist yet resolve to ~/.config/bluefin-cli, not to HOMEBREW_PREFIX.
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)
	t.Setenv("HOMEBREW_PREFIX", tmpHome)

	// Test Default Config
	cfg := DefaultConfig("bash")
	if !cfg.IsEnabled("Eza") {
		t.Error("Default config should have Eza enabled")
	}

	// Test Save and Load
	cfg.SetEnabled("Eza", false)
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	loadedCfg, err := LoadConfig("bash")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if loadedCfg.IsEnabled("Eza") {
		t.Error("Expected Eza to be disabled after save")
	}
	if !loadedCfg.IsEnabled("Starship") {
		t.Error("Expected Starship to be enabled (unchanged)")
	}
}

func TestDefaultConfigPerShell(t *testing.T) {
	// bash should not have Gsudo enabled
	bashCfg := DefaultConfig("bash")
	if bashCfg.IsEnabled("Gsudo") {
		t.Error("Default bash config should have Gsudo disabled")
	}

	// powershell SHOULD have Gsudo enabled
	pwshCfg := DefaultConfig("powershell")
	if !pwshCfg.IsEnabled("Gsudo") {
		t.Error("Default powershell config should have Gsudo enabled")
	}

	// Ugrep and Atuin follow Bluefin's cli bundle, which installs neither:
	// ugrep is aliased once present, atuin only when switched on.
	for _, tool := range []string{"Ugrep", "Atuin"} {
		if bashCfg.IsEnabled(tool) {
			t.Errorf("Default bash config should have %s disabled", tool)
		}
	}

	// powershell should NOT have Ugrep enabled
	if pwshCfg.IsEnabled("Ugrep") {
		t.Error("Default powershell config should have Ugrep disabled")
	}
}

// Finding a tool's binary turns it on, except for opt-in tools: Bluefin
// dropped atuin's shell integration, so having atuin installed must not
// hook it.
func TestInitSyncSkipsOptInTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("HOMEBREW_PREFIX", home)

	bin := t.TempDir()
	for _, name := range []string{"atuin", "direnv", "ug"} {
		if runtime.GOOS == "windows" {
			name += ".exe" // LookPath only finds PATHEXT extensions on Windows
		}
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)

	cfg := DefaultConfig("bash")
	script, err := Init("bash", cfg)
	if err != nil {
		t.Fatal(err)
	}
	for tool, want := range map[string]bool{"Atuin": false, "Direnv": true, "Ugrep": true} {
		if got := cfg.IsEnabled(tool); got != want {
			t.Errorf("after sync %s enabled = %v, want %v", tool, got, want)
		}
	}
	if !strings.Contains(script, "export BLUEFIN_SHELL_ENABLE_ATUIN=0") {
		t.Error("init script turned atuin on although it is opt-in")
	}
}

// TestSaveConfig_StateSurvivesConfigDirCreation is a regression test for
// tuna-os/bluefin-cli#584: with HOMEBREW_PREFIX set, creating
// ~/.config/bluefin-cli must not move shell.json away from the copy the
// user's shell integration actually reads.
func TestSaveConfig_StateSurvivesConfigDirCreation(t *testing.T) {
	home := t.TempDir()
	setTestHome(t, home)
	prefix := t.TempDir()
	t.Setenv("HOMEBREW_PREFIX", prefix)

	brewConfig := filepath.Join(prefix, "etc", "bluefin-cli", "shell.json")
	if err := os.MkdirAll(filepath.Dir(brewConfig), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := Config{"eza": false, "motd": false}
	data, err := json.Marshal(seed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(brewConfig, data, 0o644); err != nil {
		t.Fatal(err)
	}

	// config.Save() creates the home directory; it must not move the state.
	homeConfig := filepath.Join(home, ".config", "bluefin-cli")
	if err := os.MkdirAll(filepath.Join(homeConfig, "bundles"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig("bash")
	cfg.SetEnabled("Eza", false)
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(homeConfig, "shell.json")); !os.IsNotExist(err) {
		t.Fatalf("shell.json was created in the home config dir instead of %s", brewConfig)
	}

	loaded, err := LoadConfig("bash")
	if err != nil {
		t.Fatalf("LoadConfig() returned error: %v", err)
	}
	if loaded.IsEnabled("Eza") {
		t.Fatal("Eza opt-out was lost after creating the home config dir")
	}
	if loaded.IsEnabled("Starship") != cfg.IsEnabled("Starship") {
		t.Fatalf("LoadConfig() read the wrong file: got starship=%v, want %v",
			loaded.IsEnabled("Starship"), cfg.IsEnabled("Starship"))
	}
}

func TestLoadConfigNull(t *testing.T) {
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)
	t.Setenv("HOMEBREW_PREFIX", tmpHome)

	path, err := getConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("null"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("bash")
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg == nil || *cfg == nil {
		t.Fatal("LoadConfig returned a nil config")
	}
	cfg.SetEnabled("Eza", true)
}
