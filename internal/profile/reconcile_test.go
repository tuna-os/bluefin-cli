package profile

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/config"
	"github.com/tuna-os/bluefin-cli/internal/notice"
	"github.com/tuna-os/bluefin-cli/internal/shell"
)

// sandbox isolates HOME, viper and PATH. Every managed tool is stubbed on
// PATH so that enabling a shell can never install anything on the host.
func sandbox(t *testing.T) string {
	t.Helper()
	home, bin := t.TempDir(), t.TempDir()
	for _, tool := range shell.Tools {
		if err := os.WriteFile(filepath.Join(bin, tool.Binary), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOMEBREW_PREFIX", "")
	t.Setenv("PATH", bin)
	config.Reset()
	t.Cleanup(config.Reset)
	return home
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// capture returns what fn prints to stdout.
func capture(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	orig := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = orig }()
	runErr := fn()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

func notices(t *testing.T) *[]string {
	t.Helper()
	got := &[]string{}
	prev := notice.SetSink(func(n notice.Notice) { *got = append(*got, n.Text) })
	t.Cleanup(func() { notice.SetSink(prev) })
	return got
}

func skipOnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("reconciles unix rc files")
	}
}

func TestReconciledShells(t *testing.T) {
	if got := reconciledShells("windows"); !reflect.DeepEqual(got, []string{"powershell"}) {
		t.Errorf("windows: %v", got)
	}
	if got := reconciledShells("linux"); !reflect.DeepEqual(got, []string{"bash", "zsh", "fish"}) {
		t.Errorf("linux: %v", got)
	}
}

func TestDiffExact(t *testing.T) {
	current := &Profile{
		Flavor:        "auto",
		Tools:         map[string]bool{"b": true, "d": true},
		EnabledShells: []string{"bash", "zsh", "ash"},
	}
	want := &Profile{
		Tools:         map[string]bool{"a": true, "b": false, "c": true, "d": true, "e": true, "f": true},
		EnabledShells: []string{"bash", "fish", "nu"},
	}
	expected := []string{
		"tool a: off -> on",
		"tool b: on -> off",
		"tool c: off -> on",
		"tool e: off -> on",
		"tool f: off -> on",
		"shell fish: disabled -> enabled",
		"shell nu: disabled -> enabled",
		"shell zsh: enabled -> disabled",
		"shell ash: enabled -> disabled",
	}
	// Repeated because Go randomizes map iteration order.
	for range 20 {
		if got := Diff(current, want); !reflect.DeepEqual(got, expected) {
			t.Fatalf("Diff() = %q, want %q", got, expected)
		}
	}
}

func TestExportListsEnabledShellsSorted(t *testing.T) {
	skipOnWindows(t)
	home := sandbox(t)
	for _, sh := range []string{"zsh", "bash", "fish", "ash"} {
		if err := shell.Toggle(sh, true); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(home, ".config", "bluefin-cli", "shell.json"), `{"eza":false}`)

	want := []string{"ash", "bash", "fish", "zsh"}
	for range 20 {
		p, err := Export("bash")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p.EnabledShells, want) {
			t.Fatalf("EnabledShells = %v, want %v", p.EnabledShells, want)
		}
		if !reflect.DeepEqual(p.Tools, map[string]bool{"eza": false}) {
			t.Fatalf("Tools = %v", p.Tools)
		}
	}
}

func TestExportFallsBackToDefaultTools(t *testing.T) {
	home := sandbox(t)
	put(t, filepath.Join(home, ".config", "bluefin-cli", "shell.json"), "{")

	p, err := Export("bash")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]bool(*shell.DefaultConfig("bash")); !reflect.DeepEqual(p.Tools, want) {
		t.Errorf("Tools = %v, want defaults %v", p.Tools, want)
	}
}

func TestSaveToStdout(t *testing.T) {
	p := &Profile{Version: 1, Flavor: "mocha"}
	data, err := p.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, path := range []string{"-", ""} {
		out, err := capture(t, func() error { return p.Save(path) })
		if err != nil || out != string(data) {
			t.Errorf("Save(%q) printed %q, err %v", path, out, err)
		}
	}

	file := filepath.Join(t.TempDir(), "read-only")
	put(t, file, "")
	readOnly, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = readOnly.Close() }()
	orig := os.Stdout
	os.Stdout = readOnly
	defer func() { os.Stdout = orig }()
	if err := p.Save("-"); err == nil {
		t.Error("expected the stdout write error")
	}
}

func TestLoadAndParseReportCause(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load: %v", err)
	}
	if _, err := Parse([]byte("{")); err == nil || !strings.HasPrefix(err.Error(), "parsing profile: ") {
		t.Errorf("Parse: %v", err)
	}
	p, err := Parse([]byte(`{"version":1,"tools":{"eza":true}}`))
	if err != nil || !p.Tools["eza"] {
		t.Errorf("single tool lost: %+v, %v", p, err)
	}
	p, err = Parse([]byte(`{"version":1,"tools":{}}`))
	if err != nil || p.Tools != nil {
		t.Errorf("empty tools not normalized: %#v, %v", p, err)
	}
}

func TestApplyReconcilesState(t *testing.T) {
	skipOnWindows(t)
	home := sandbox(t)
	// bash already matches; zsh must be disabled and fish enabled.
	if err := shell.Toggle("zsh", true); err != nil {
		t.Fatal(err)
	}
	p := &Profile{Version: 1, Flavor: "mocha", Tools: map[string]bool{"eza": true}, EnabledShells: []string{"fish", "nu"}}

	out, err := capture(t, p.Apply)
	if err != nil {
		t.Fatal(err)
	}
	if want := "flavor: mocha\ntools: 1 configured\nshell zsh: false\nshell fish: true\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
	status := shell.CheckStatus()
	if status["bash"] || status["zsh"] || !status["fish"] {
		t.Errorf("status = %v", status)
	}
	config.Reset()
	if err := config.Init(); err != nil {
		t.Fatal(err)
	}
	if got := config.GetUIFlavor(); got != "mocha" {
		t.Errorf("persisted flavor = %q", got)
	}
	saved, err := shell.LoadConfig("bash")
	if err != nil || !reflect.DeepEqual(map[string]bool(*saved), p.Tools) {
		t.Errorf("saved tools = %v, %v", saved, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "bluefin-cli", "shell.json")); err != nil {
		t.Error(err)
	}
}

func TestApplyEnablesEveryListedShell(t *testing.T) {
	skipOnWindows(t)
	sandbox(t)
	p := &Profile{Version: 1, EnabledShells: []string{"bash", "zsh", "fish"}}
	if _, err := capture(t, p.Apply); err != nil {
		t.Fatal(err)
	}
	status := shell.CheckStatus()
	if !status["bash"] || !status["zsh"] || !status["fish"] {
		t.Errorf("status = %v", status)
	}
}

func TestApplyLeavesMatchingStateAlone(t *testing.T) {
	skipOnWindows(t)
	home := sandbox(t)
	got := notices(t)

	out, err := capture(t, (&Profile{Version: 1, Tools: map[string]bool{}}).Apply)
	if err != nil {
		t.Fatal(err)
	}
	if out != "" || len(*got) != 0 {
		t.Errorf("output = %q, notices = %q", out, *got)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "bluefin-cli")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("nothing should have been written: %v", err)
	}
}

func TestApplyErrors(t *testing.T) {
	skipOnWindows(t)
	for _, tc := range []struct {
		name, prefix string
		profile      Profile
		breakState   func(t *testing.T, home string)
	}{
		{"flavor", "saving flavor: ", Profile{Flavor: "mocha"}, blockConfigDir},
		{"tools", "saving tool config: ", Profile{Tools: map[string]bool{"eza": true}}, blockConfigDir},
		{"shell", "toggling bash: ", Profile{EnabledShells: []string{"bash"}}, func(t *testing.T, home string) {
			if err := os.Mkdir(filepath.Join(home, ".bashrc"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.breakState(t, sandbox(t))
			_, err := capture(t, tc.profile.Apply)
			if err == nil || !strings.HasPrefix(err.Error(), tc.prefix) {
				t.Errorf("Apply() = %v, want prefix %q", err, tc.prefix)
			}
		})
	}
}

// blockConfigDir puts a file where the config directory belongs.
func blockConfigDir(t *testing.T, home string) {
	put(t, filepath.Join(home, ".config", "bluefin-cli"), "")
}
