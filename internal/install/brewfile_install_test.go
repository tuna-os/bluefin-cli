package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stubManagers replaces PATH with a directory holding the given shell scripts
// and returns that directory and the path of a Brewfile with the given content.
func stubManagers(t *testing.T, brewfile string, stubs map[string]string) (dir, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stub package managers are shell scripts")
	}
	dir = t.TempDir()
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	path = filepath.Join(dir, "Brewfile")
	if err := os.WriteFile(path, []byte(brewfile), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("LOCALAPPDATA", "")
	return dir, path
}

func TestInstallBrewfileAllReportsFailedPackages(t *testing.T) {
	dir, path := stubManagers(t, "choco \"bad\"\nchoco \"good\"\nchoco \"worse\"\n", map[string]string{
		"choco": `echo "$4" >> "${0%/*}/log"; [ "$4" = good ]` + "\n",
	})

	err := InstallBrewfileAll(path)
	if err == nil {
		t.Fatal("expected an error for the failed packages")
	}
	for _, name := range []string{"bad", "worse"} {
		if !strings.Contains(err.Error(), "choco "+name) {
			t.Errorf("error %q does not name %q", err, name)
		}
	}
	if strings.Contains(err.Error(), "good") {
		t.Errorf("error %q names a package that installed", err)
	}
	log, readErr := os.ReadFile(filepath.Join(dir, "log"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if got, want := string(log), "bad\ngood\nworse\n"; got != want {
		t.Errorf("install attempts = %q, want %q", got, want)
	}
}

func TestInstallBrewfileAllSkipsAbsentManager(t *testing.T) {
	_, path := stubManagers(t, "choco \"good\"\n", nil)

	if err := InstallBrewfileAll(path); err != nil {
		t.Fatalf("absent manager must be skipped, got %v", err)
	}
}

func TestInstallBrewfileAllAcceptsInstalledWingetPackage(t *testing.T) {
	_, path := stubManagers(t, "winget \"Git.Git\"\n", map[string]string{
		"winget": `[ "$1" = list ] || exit 1
echo "Name  Id       Version"
echo "-----------------------"
echo "Git   Git.Git  2.0"
`,
	})

	if err := InstallBrewfileAll(path); err != nil {
		t.Fatalf("installed winget package reported as failed: %v", err)
	}
}

// Chocolatey can pass a package's own exit code through, so a good install that
// needs a reboot exits 3010 or 1641 unless choco is told to ignore those codes.
// A shell cannot exit with them, so the stub fails whenever the flag is missing.
func TestInstallBrewfileAllIgnoresChocoPackageExitCodes(t *testing.T) {
	_, path := stubManagers(t, "choco \"reboots\"\n", map[string]string{
		"choco": `for a in "$@"; do [ "$a" = --ignore-package-exit-codes ] && exit 0; done
exit 194
`,
	})

	if err := InstallBrewfileAll(path); err != nil {
		t.Fatalf("successful choco install reported as failed: %v", err)
	}
}

// A Microsoft Store package is in the msstore source, so a `winget list` that
// is limited to the winget source does not show it.
func TestInstallBrewfileAllAcceptsInstalledStorePackage(t *testing.T) {
	_, path := stubManagers(t, "winget \"9NBLGGH4NNS1\"\n", map[string]string{
		"winget": `[ "$1" = list ] || exit 43
case "$*" in *"--source winget"*) exit 20 ;; esac
echo "Name          Id            Version"
echo "-----------------------------------"
echo "App Installer 9NBLGGH4NNS1  1.0"
`,
	})

	if err := InstallBrewfileAll(path); err != nil {
		t.Fatalf("installed Store package reported as failed: %v", err)
	}
}

func TestInstallBrewfileAllReportsMissingWingetPackage(t *testing.T) {
	_, path := stubManagers(t, "winget \"No.Such\"\n", map[string]string{
		"winget": "exit 20\n",
	})

	err := InstallBrewfileAll(path)
	if err == nil || !strings.Contains(err.Error(), "winget No.Such") {
		t.Fatalf("error = %v, want it to name the winget package", err)
	}
}
