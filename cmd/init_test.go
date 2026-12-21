package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/pflag"
	"github.com/tuna-os/bluefin-cli/internal/shell"
)

func TestInitCommandOverridesBypassWarmCache(t *testing.T) {
	tests := []struct {
		name     string
		flag     string
		wantLine string
	}{
		{
			name:     "motd",
			flag:     "motd",
			wantLine: "export BLUEFIN_SHELL_ENABLE_MOTD=0",
		},
		{
			name:     "tool",
			flag:     "starship",
			wantLine: "export BLUEFIN_SHELL_ENABLE_STARSHIP=0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			path := t.TempDir()
			t.Setenv("PATH", path)
			if tt.flag == "starship" {
				binary := "starship"
				if runtime.GOOS == "windows" {
					binary += ".exe"
				}
				if err := os.WriteFile(filepath.Join(path, binary), nil, 0o755); err != nil {
					t.Fatal(err)
				}
			}

			cachePath := filepath.Join(home, ".cache", "bluefin-cli", "init-bash.sh")
			cacheContents := "# bluefin-cli init cache " + shell.Version + "\n# cached script\n"
			if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cachePath, []byte(cacheContents), 0o644); err != nil {
				t.Fatal(err)
			}
			future := time.Now().Add(time.Hour)
			if err := os.Chtimes(cachePath, future, future); err != nil {
				t.Fatal(err)
			}

			var changedFlags []struct {
				flag    string
				value   string
				changed bool
			}
			initCmd.Flags().VisitAll(func(flag *pflag.Flag) {
				changedFlags = append(changedFlags, struct {
					flag    string
					value   string
					changed bool
				}{flag: flag.Name, value: flag.Value.String(), changed: flag.Changed})
				flag.Changed = false
			})
			t.Cleanup(func() {
				for _, old := range changedFlags {
					flag := initCmd.Flags().Lookup(old.flag)
					_ = flag.Value.Set(old.value)
					flag.Changed = old.changed
				}
			})
			if err := initCmd.Flags().Set(tt.flag, "false"); err != nil {
				t.Fatal(err)
			}

			stdout, err := captureInitCommandOutput(t, func() error {
				return initCmd.RunE(initCmd, []string{"bash"})
			})
			if err != nil {
				t.Fatalf("init command: %v", err)
			}
			if !strings.Contains(stdout, tt.wantLine) {
				t.Errorf("init output missing override %q:\n%s", tt.wantLine, stdout)
			}
			if strings.Contains(stdout, "cached script") {
				t.Errorf("init served warm cache despite override:\n%s", stdout)
			}
			if got, err := os.ReadFile(cachePath); err != nil {
				t.Fatalf("read init cache: %v", err)
			} else if string(got) != cacheContents {
				t.Errorf("override modified init cache:\n%s", got)
			}
		})
	}
}

func captureInitCommandOutput(t *testing.T, run func() error) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = originalStdout }()

	var output bytes.Buffer
	readDone := make(chan error, 1)
	go func() {
		_, err := io.Copy(&output, reader)
		readDone <- err
	}()

	runErr := run()
	os.Stdout = originalStdout
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-readDone; err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	return output.String(), runErr
}
