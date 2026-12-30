package install

// Tests for the Brewfile editing helpers (AddToBrewfile / RemoveFromBrewfile
// / HomeBrewfile). These manipulate the user's Brewfile — the untested
// module was the whole brewfile.go, which is pure file logic and runs
// without Homebrew installed.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddToBrewfile_RejectsInvalidKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	err := AddToBrewfile(path, "git", "bogus")
	if err == nil {
		t.Fatal("AddToBrewfile with invalid kind expected error")
	}
	if !strings.Contains(err.Error(), "kind must be one of") {
		t.Errorf("error = %v, want 'kind must be one of'", err)
	}
	// The invalid call must not create the file.
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Error("invalid AddToBrewfile created the Brewfile")
	}
}

func TestAddToBrewfile_RejectsInvalidName(t *testing.T) {
	names := map[string]string{
		"injection":  "x\"\nbrew \"evil",
		"quote":      "a\"b",
		"newline":    "a\nb",
		"carriage":   "a\rb",
		"backslash":  "a\\b",
		"tab":        "a\tb",
		"nul":        "a\x00b",
		"del":        "a\x7fb",
		"empty":      "",
		"whitespace": "  \t ",
		// A Brewfile is Ruby: inside a double-quoted string these run code.
		"interp-code":  "a#{system(%q(id))}",
		"interp-gvar":  "a#$HOME",
		"interp-ivar":  "a#@x",
		"interp-plain": "#{1}",
		"hash-only":    "a#b",
	}
	for label, name := range names {
		t.Run(label+"/absent", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Brewfile")
			if err := AddToBrewfile(path, name, "brew"); err == nil {
				t.Fatalf("AddToBrewfile(%q) expected error", name)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Errorf("invalid name created the Brewfile (stat err: %v)", err)
			}
		})
		t.Run(label+"/unchanged", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Brewfile")
			const before = "brew \"git\"\n"
			if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := AddToBrewfile(path, name, "brew"); err == nil {
				t.Fatalf("AddToBrewfile(%q) expected error", name)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != before {
				t.Errorf("invalid name modified the Brewfile: %q", got)
			}
		})
	}
}

func TestAddToBrewfile_AppendsAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")

	if err := AddToBrewfile(path, "git", "brew"); err != nil {
		t.Fatalf("AddToBrewfile(brew git): %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read Brewfile: %v", err)
	}
	if string(data) != "brew \"git\"\n" {
		t.Errorf("Brewfile = %q, want %q", data, "brew \"git\"\n")
	}

	// Duplicate is a no-op.
	if err := AddToBrewfile(path, "git", "brew"); err != nil {
		t.Fatalf("AddToBrewfile duplicate: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "brew \"git\"\n" {
		t.Errorf("duplicate add changed Brewfile: %q", data)
	}

	// Different kind appends.
	if err := AddToBrewfile(path, "firefox", "cask"); err != nil {
		t.Fatalf("AddToBrewfile(cask firefox): %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "brew \"git\"\ncask \"firefox\"\n" {
		t.Errorf("Brewfile = %q, want both entries", data)
	}
}

func TestAddToBrewfile_AppendsToExistingEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte("tap \"foo/bar\"\nbrew \"jq\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AddToBrewfile(path, "git", "brew"); err != nil {
		t.Fatalf("AddToBrewfile: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "tap \"foo/bar\"\nbrew \"jq\"\nbrew \"git\"\n" {
		t.Errorf("Brewfile = %q, want appended without disturbing existing lines", data)
	}
}

func TestAddToBrewfile_NoTrailingNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte(`brew "jq"`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AddToBrewfile(path, "git", "brew"); err != nil {
		t.Fatalf("AddToBrewfile: %v", err)
	}
	data, _ := os.ReadFile(path)
	if want := "brew \"jq\"\nbrew \"git\"\n"; string(data) != want {
		t.Errorf("Brewfile = %q, want %q", data, want)
	}
}

func TestAddToBrewfile_SameNameOtherKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte("brew \"docker\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const want = "brew \"docker\"\ncask \"docker\"\n"
	// The second add has the same kind and name, so it changes nothing.
	for range 2 {
		if err := AddToBrewfile(path, "docker", "cask"); err != nil {
			t.Fatalf("AddToBrewfile: %v", err)
		}
		data, _ := os.ReadFile(path)
		if string(data) != want {
			t.Errorf("Brewfile = %q, want %q", data, want)
		}
	}
}

func TestRemoveFromBrewfile_RemovesOnlyMatchingEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	content := "tap \"foo/bar\"\nbrew \"git\"\nbrew \"jq\"\ncask \"firefox\"\n# keep me\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := RemoveFromBrewfile(path, []string{"git", "firefox"}); err != nil {
		t.Fatalf("RemoveFromBrewfile: %v", err)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	for _, want := range []string{"tap \"foo/bar\"", "brew \"jq\"", "# keep me"} {
		if !strings.Contains(got, want) {
			t.Errorf("removed line %q should remain: %q", want, got)
		}
	}
	for _, banned := range []string{"brew \"git\"", "cask \"firefox\""} {
		if strings.Contains(got, banned) {
			t.Errorf("line %q should have been removed: %q", banned, got)
		}
	}
}

func TestRemoveFromBrewfile_NoMatchErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte("brew \"git\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := RemoveFromBrewfile(path, []string{"nonexistent"})
	if err == nil || !strings.Contains(err.Error(), "no matching entries") {
		t.Errorf("RemoveFromBrewfile no-match error = %v, want 'no matching entries'", err)
	}
	// File must be untouched.
	data, _ := os.ReadFile(path)
	if string(data) != "brew \"git\"\n" {
		t.Errorf("failed removal modified the file: %q", data)
	}
}

func TestRemoveFromBrewfile_MissingFileErrors(t *testing.T) {
	err := RemoveFromBrewfile(filepath.Join(t.TempDir(), "nope"), []string{"git"})
	if err == nil {
		t.Error("RemoveFromBrewfile on missing file expected error")
	}
}

func TestHomeBrewfile(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome)

	// No Brewfile yet → default path under HOME.
	got := HomeBrewfile()
	want := filepath.Join(tmpHome, "Brewfile")
	if got != want {
		t.Errorf("HomeBrewfile() = %q, want %q", got, want)
	}

	// Existing .Brewfile is preferred.
	dot := filepath.Join(tmpHome, ".Brewfile")
	if err := os.WriteFile(dot, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := HomeBrewfile(); got != dot {
		t.Errorf("HomeBrewfile() = %q, want existing .Brewfile %q", got, dot)
	}
}

func TestRemoveFromBrewfile_RemovesEveryKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte("tap \"foo/bar\"\n# keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, kind := range PackageKinds {
		name := "Foo." + kind
		names = append(names, name)
		if err := AddToBrewfile(path, name, kind); err != nil {
			t.Fatalf("AddToBrewfile(%s): %v", kind, err)
		}
	}

	if err := RemoveFromBrewfile(path, names); err != nil {
		t.Fatalf("RemoveFromBrewfile: %v", err)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	for _, kind := range PackageKinds {
		if strings.Contains(got, "Foo."+kind) {
			t.Errorf("%s entry should have been removed: %q", kind, got)
		}
	}
	for _, want := range []string{"tap \"foo/bar\"", "# keep me"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q should remain: %q", want, got)
		}
	}
	if pkgs, err := GetBrewfilePackages(path); err != nil || len(pkgs) != 0 {
		t.Errorf("GetBrewfilePackages = %v, %v; want no packages", pkgs, err)
	}
}
