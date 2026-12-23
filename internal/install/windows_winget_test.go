//go:build !windows

// These tests put a POSIX shell stub named winget on PATH to check that the
// bundle and picker flows go through the shared adapter. A `#!/bin/sh` stub is
// not executable on Windows; the adapter's own tests in internal/pkgmanager
// use an in-process stub and run everywhere.
package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stubWinget puts a winget on PATH that logs its arguments, prints table for
// `winget list` and fails everything else. It returns the
// stub directory, for readCalls.
func stubWinget(t *testing.T, table string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$CALL_LOG\"\n" +
		"[ \"$1\" = list ] || exit 1\nprintf '%s' \"$WINGET_TABLE\"\n"
	if err := os.WriteFile(filepath.Join(dir, "winget"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("CALL_LOG", log)
	t.Setenv("WINGET_TABLE", table)
	return dir
}

func TestMarkInstalledWingetMatchesOnlyTheIDColumn(t *testing.T) {
	dir := stubWinget(t, "Name             Id            Version\n"+
		"--------------------------------------\n"+
		"Git              Git.Git       2.50\n"+
		"Tool for Foo.Bar Example.Tool  1.0\n")

	got := markInstalledWinget([]Package{{ID: "git.git"}, {ID: "Foo.Bar"}, {ID: "Example.Tool"}})
	if !got[0].Installed || !got[2].Installed {
		t.Errorf("installed ids not marked: %+v", got)
	}
	if got[1].Installed {
		t.Error("Foo.Bar is only part of another package's name, but was marked installed")
	}
	if calls := readCalls(t, dir); len(calls) != 1 {
		t.Errorf("winget ran %d times, want one list call: %q", len(calls), calls)
	}
}

func TestInstallWindowsManifestPackageSkipsInstalled(t *testing.T) {
	dir := stubWinget(t, "Name Id      Version\n--------------------\nGit  Git.Git 2.50\n")

	if err := installWindowsManifestPackage([]string{"winget"}, WindowsPackage{Name: "Git", ID: "Git.Git"}); err != nil {
		t.Fatal(err)
	}
	for _, call := range readCalls(t, dir) {
		if strings.HasPrefix(call, "install") {
			t.Errorf("already installed, but ran winget %s", call)
		}
	}
}
