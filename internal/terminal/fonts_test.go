package terminal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestReplaceKeyLine(t *testing.T) {
	tests := []struct {
		name    string
		content string
		key     string
		newLine string
		want    string
	}{
		{
			name:    "replaces single occurrence",
			content: "font_family Fira Code\nother stuff\n",
			key:     "font_family",
			newLine: "font_family JetBrainsMono Nerd Font",
			want:    "font_family JetBrainsMono Nerd Font\nother stuff\n",
		},
		{
			name:    "preserves indentation",
			content: "  font_family Fira Code\nother stuff\n",
			key:     "font_family",
			newLine: "font_family JetBrainsMono Nerd Font",
			want:    "  font_family JetBrainsMono Nerd Font\nother stuff\n",
		},
		{
			name:    "no match returns original",
			content: "font_size 12\nother stuff\n",
			key:     "font_family",
			newLine: "font_family JetBrainsMono Nerd Font",
			want:    "font_size 12\nother stuff\n",
		},
		{
			name:    "replaces multiple occurrences",
			content: "font_family A\nfont_family B\n",
			key:     "font_family",
			newLine: "font_family X",
			want:    "font_family X\nfont_family X\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := replaceKeyLine(tt.content, tt.key, tt.newLine)
			if got != tt.want {
				t.Errorf("replaceKeyLine() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpdateAlacrittyFont(t *testing.T) {
	const font = "JetBrainsMono Nerd Font"
	tests := []struct {
		name      string
		content   string
		wantSize  int64
		wantStyle string
	}{
		{name: "no font section", content: "[window]\nopacity = 1.0\n"},
		{name: "font with only size", content: "[font]\nsize = 12\n", wantSize: 12},
		{
			name:      "inline normal table",
			content:   "[font]\nnormal = { family = \"Old\", style = \"Regular\" }\n",
			wantStyle: "Regular",
		},
		{
			name:      "inline normal table without family",
			content:   "[font]\nnormal = { style = \"Regular\" }\n",
			wantStyle: "Regular",
		},
		{
			name:      "existing font.normal table",
			content:   "[font]\nsize = 12\n\n[font.normal]\nfamily = 'Old' # mine\nstyle = \"Regular\"\n\n[font.bold]\nfamily = \"Bold\"\n",
			wantSize:  12,
			wantStyle: "Regular",
		},
		{
			name:      "font.normal table without family",
			content:   "[font.normal]\nstyle = \"Regular\"\n",
			wantStyle: "Regular",
		},
		{
			name:      "dotted normal keys",
			content:   "[font]\nnormal.style = \"Regular\"\n",
			wantStyle: "Regular",
		},
		{name: "stray family from earlier versions", content: "[font]\nfamily = \"Old\"\nsize = 12\n", wantSize: 12},
		{name: "CRLF line endings", content: "[font]\r\nsize = 12\r\n", wantSize: 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfgPath := filepath.Join(dir, "alacritty.toml")
			if err := os.WriteFile(cfgPath, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}

			if err := updateAlacrittyFont(dir, font); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			var cfg struct {
				Font map[string]any `toml:"font"`
			}
			if err := toml.Unmarshal(got, &cfg); err != nil {
				t.Fatalf("invalid TOML: %v\n%s", err, got)
			}
			normal, _ := cfg.Font["normal"].(map[string]any)
			if normal["family"] != font {
				t.Errorf("font.normal.family = %v, want %q\n%s", normal["family"], font, got)
			}
			if _, ok := cfg.Font["family"]; ok {
				t.Errorf("unexpected family key directly under font:\n%s", got)
			}
			if tt.wantSize != 0 && cfg.Font["size"] != tt.wantSize {
				t.Errorf("font.size = %v, want %d", cfg.Font["size"], tt.wantSize)
			}
			if tt.wantStyle != "" && normal["style"] != tt.wantStyle {
				t.Errorf("font.normal.style = %v, want %q", normal["style"], tt.wantStyle)
			}
		})
	}
}

func TestUpdateAlacrittyFontLeavesUnsupportedConfigUntouched(t *testing.T) {
	for _, initial := range []string{
		"font = { size = 12 }\n",
		"[font\n",
	} {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "alacritty.toml")
		if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := updateAlacrittyFont(dir, "JetBrainsMono Nerd Font"); err == nil {
			t.Errorf("%q: expected an error", initial)
		}
		got, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != initial {
			t.Errorf("config changed: %q, want %q", got, initial)
		}
	}
}

func TestUpdateKittyFont(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "kitty.conf")
	initial := "font_family Fira Code\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateKittyFont(dir, "JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "font_family JetBrainsMono Nerd Font") {
		t.Errorf("expected font family update, got: %s", got)
	}
}

func TestUpdateWezTermFont(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".wezterm.lua")
	initial := "local wezterm = require 'wezterm'\nlocal config = wezterm.config_builder()\nconfig.font = wezterm.font 'Fira Code Nerd Font'\nreturn config\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateWezTermFont(dir, "JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "config.font = wezterm.font 'JetBrainsMono Nerd Font'") {
		t.Errorf("expected font update, got: %s", got)
	}
}

func TestUpdateWezTermFontInsertsBeforeReturnConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".wezterm.lua")
	initial := "local config = wezterm.config_builder()\nconfig.window_padding = { left = 8 }\nreturn config\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateWezTermFont(dir, "JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "local config = wezterm.config_builder()\nconfig.window_padding = { left = 8 }\nconfig.font = wezterm.font 'JetBrainsMono Nerd Font'\nreturn config\n"
	if string(got) != want {
		t.Errorf("config = %q, want %q", got, want)
	}
}

func TestUpdateGhosttyFont(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	// os.UserHomeDir() reads USERPROFILE on Windows and HOME on unix; set both
	// so ghosttyConfigDir resolves to the temp dir on every platform.
	t.Setenv("USERPROFILE", dir)
	// ghosttyConfigDir uses os.UserHomeDir(); override by creating the config dir structure
	ghosttyDir := filepath.Join(dir, ".config", "ghostty")
	if err := os.MkdirAll(ghosttyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "some-setting = value\n"
	if err := os.WriteFile(filepath.Join(ghosttyDir, "config"), []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateGhosttyFont("JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(ghosttyDir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "font-family = JetBrainsMono Nerd Font") {
		t.Errorf("expected font-family in config, got: %s", got)
	}
	if !strings.Contains(string(got), markerStart) {
		t.Errorf("expected managed block start marker, got: %s", got)
	}
}

func TestUpdateGhosttyFontManagedBlockAtEOF(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	ghosttyDir := filepath.Join(dir, ".config", "ghostty")
	if err := os.MkdirAll(ghosttyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "some-setting = value\n" + markerStart + "\nold setting\n" + markerEnd
	cfgPath := filepath.Join(ghosttyDir, "config")
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateGhosttyFont("JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), markerStart) != 1 || strings.Contains(string(got), "old setting") {
		t.Errorf("expected old managed block to be replaced, got: %s", got)
	}
	if !strings.HasPrefix(string(got), "some-setting = value\n\n"+markerStart) {
		t.Errorf("expected unmanaged setting to be preserved, got: %s", got)
	}
}

func TestUpdateGhosttyFontIgnoresReversedManagedMarkers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	ghosttyDir := filepath.Join(dir, ".config", "ghostty")
	if err := os.MkdirAll(ghosttyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "some-setting = value\n" + markerEnd + "\nkeep this\n" + markerStart + "\nold setting\n"
	cfgPath := filepath.Join(ghosttyDir, "config")
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateGhosttyFont("JetBrainsMono Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "some-setting = value\n"+markerEnd+"\nkeep this\n"+markerStart+"\nold setting") {
		t.Errorf("expected reversed markers and their contents to remain untouched, got: %s", got)
	}
}

func TestUpdateKittyFontCommentedSetting(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "kitty.conf")
	initial := "# font_family monospace\nfont_size 12\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateKittyFont(dir, "Hack Nerd Font"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	want := initial + "font_family Hack Nerd Font\n"
	if string(got) != want {
		t.Errorf("config = %q, want %q", got, want)
	}
}

func TestUpdateWezTermFontCommentedSetting(t *testing.T) {
	for _, comment := range []string{
		"-- config.font = wezterm.font 'X'",
		"-- config.font=wezterm.font 'X'",
	} {
		t.Run(comment, func(t *testing.T) {
			dir := t.TempDir()
			cfgPath := filepath.Join(dir, ".wezterm.lua")
			initial := "local config = {}\n" + comment + "\nreturn config\n"
			if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
				t.Fatal(err)
			}

			if err := updateWezTermFont(dir, "Hack Nerd Font"); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			want := "local config = {}\n" + comment + "\nconfig.font = wezterm.font 'Hack Nerd Font'\nreturn config\n"
			if string(got) != want {
				t.Errorf("config = %q, want %q", got, want)
			}
		})
	}
}
