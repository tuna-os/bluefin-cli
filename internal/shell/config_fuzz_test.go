package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzLoadConfig(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"glow":true}`))
	f.Add([]byte(`{"glow":`))

	f.Fuzz(func(t *testing.T, data []byte) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("HOMEBREW_PREFIX", "")

		dir := filepath.Join(home, ".config", "bluefin-cli")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "shell.json"), data, 0644); err != nil {
			t.Fatal(err)
		}

		cfg, err := LoadConfig("bash")
		if err != nil {
			return
		}
		if cfg == nil || *cfg == nil {
			t.Fatal("LoadConfig returned a nil config without an error")
		}
		for key := range *cfg {
			cfg.SetEnabled(key, true)
		}
		if _, err := Init("bash", cfg); err != nil {
			return
		}
	})
}
