package pkgmanager

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const gitTable = "Name Id      Version\n--------------------\nGit  Git.Git 2.50\n"

// stubWinget replaces process access with an in-process stub, so these tests
// run on every OS. onPath lists the executables found on PATH; list answers
// `winget list` and run answers everything else. Every command line is
// recorded in the returned slice.
func stubWinget(t *testing.T, onPath []string, list func() (string, error), run func(call string) error) *[]string {
	t.Helper()
	origLookPath, origRun, origOutput := wingetLookPath, wingetRun, wingetOutput
	t.Cleanup(func() {
		wingetLookPath, wingetRun, wingetOutput = origLookPath, origRun, origOutput
	})
	t.Setenv("LOCALAPPDATA", "")

	var calls []string
	record := func(name string, args []string) string {
		call := strings.Join(append([]string{name}, args...), " ")
		calls = append(calls, call)
		return call
	}
	wingetLookPath = func(name string) (string, error) {
		if slices.Contains(onPath, name) {
			return name, nil
		}
		return "", os.ErrNotExist
	}
	wingetRun = func(name string, args ...string) error {
		return run(record(name, args))
	}
	wingetOutput = func(name string, args ...string) ([]byte, error) {
		record(name, args)
		out, err := list()
		return []byte(out), err
	}
	return &calls
}

func notInstalled() (string, error) { return "", errors.New("exit status 1") }

func wantCalls(t *testing.T, got *[]string, want ...string) {
	t.Helper()
	if !slices.Equal(*got, want) {
		t.Errorf("calls:\n  %s\nwant:\n  %s", strings.Join(*got, "\n  "), strings.Join(want, "\n  "))
	}
}

const (
	listGit        = "winget list --id Git.Git --exact --source winget --accept-source-agreements"
	installFlags   = " --source winget --accept-source-agreements --accept-package-agreements --silent"
	installGitID   = "winget install --id Git.Git --exact" + installFlags
	installGitName = "winget install --name Git.Git" + installFlags
)

func TestDetectWingetPrefersPathThenLocalAppData(t *testing.T) {
	stubWinget(t, nil, nil, nil)
	if got := DetectWinget(); got != "" {
		t.Fatalf("DetectWinget() = %q without winget, want none", got)
	}

	localAppData := t.TempDir()
	link := filepath.Join(localAppData, "Microsoft", "WinGet", "Links", "winget.exe")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOCALAPPDATA", localAppData)
	if got := DetectWinget(); got != link {
		t.Errorf("DetectWinget() = %q, want the link %q", got, link)
	}

	wingetLookPath = func(name string) (string, error) { return "/path/" + name, nil }
	if got := DetectWinget(); got != "/path/winget" {
		t.Errorf("DetectWinget() = %q, want the one on PATH", got)
	}
}

func TestInstallWingetSkipsInstalled(t *testing.T) {
	calls := stubWinget(t, []string{"winget", "gsudo"},
		func() (string, error) { return gitTable, nil },
		func(string) error { return nil })

	if err := InstallWinget("Git.Git"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, calls, listGit)
}

func TestInstallWingetUsesGsudo(t *testing.T) {
	calls := stubWinget(t, []string{"winget", "gsudo"}, notInstalled, func(string) error { return nil })

	if err := InstallWinget("Git.Git"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, calls, listGit, "gsudo "+installGitID)
}

func TestInstallWingetFallsBackWhenGsudoFails(t *testing.T) {
	calls := stubWinget(t, []string{"winget", "gsudo"}, notInstalled, func(call string) error {
		if strings.HasPrefix(call, "gsudo") {
			return errors.New("elevation refused")
		}
		return nil
	})

	if err := InstallWinget("Git.Git"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, calls, listGit, "gsudo "+installGitID, installGitID)
}

func TestInstallWingetRetriesByName(t *testing.T) {
	calls := stubWinget(t, []string{"winget"}, notInstalled, func(call string) error {
		if strings.Contains(call, "--id") {
			return errors.New("no package found")
		}
		return nil
	})

	if err := InstallWinget("Git.Git"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, calls, listGit, installGitID, installGitName)
}

func TestInstallWingetChecksAgainAfterFailure(t *testing.T) {
	for _, installedAfter := range []bool{true, false} {
		lists := 0
		calls := stubWinget(t, []string{"winget"}, func() (string, error) {
			lists++
			if installedAfter && lists == 2 {
				return gitTable, nil
			}
			return notInstalled()
		}, func(string) error { return errors.New("exit status 1") })

		if err := InstallWinget("Git.Git"); (err == nil) != installedAfter {
			t.Errorf("installed after failure: %v, got error %v", installedAfter, err)
		}
		wantCalls(t, calls, listGit, installGitID, installGitName, listGit)
	}
}

func TestInstalledWingetIDsUsesOnlyTheIDColumn(t *testing.T) {
	calls := stubWinget(t, []string{"winget"}, func() (string, error) {
		return "Name             Id            Version\r\n" +
			"--------------------------------------\r\n" +
			"Tool for Foo.Bar Example.Tool  1.0\r\n" +
			"微信输入法       Tencent.WeType 1.2\r\n", nil
	}, nil)

	got, err := InstalledWingetIDs()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]bool{"example.tool": true, "tencent.wetype": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
	wantCalls(t, calls, "winget list --source winget --accept-source-agreements")

	if WingetInstalled("Foo.Bar") {
		t.Error("an id that appears only in the Name column counts as installed")
	}
}

func TestParseWingetTableHeaders(t *testing.T) {
	want := []WingetPackage{{Name: "Git", ID: "Git.Git"}}
	for name, raw := range map[string]string{
		"spinner before header": "\r   - \r   \\ \r        \r" + strings.ReplaceAll(gitTable, "\n", "\r\n"),
		"uppercase label":       "Nom  ID      Version\n--------------------\nGit  Git.Git 2.50\n",
		"localized label":       "Имя  ИД      Версия\n--------------------\nGit  Git.Git 2.50\n",
		"double-width labels":   "名称 ID      版本\n--------------------\nGit  Git.Git 2.50\n",
	} {
		if got := ParseWingetTable(raw); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
	if got := ParseWingetTable("No installed package found matching input criteria.\n"); got != nil {
		t.Errorf("message without a table parsed as %+v", got)
	}
}

func TestPrimeGsudoCache(t *testing.T) {
	calls := stubWinget(t, []string{"gsudo"}, nil, func(string) error { return nil })
	if err := PrimeGsudoCache(); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, calls, "gsudo cache on")

	stubWinget(t, nil, nil, nil)
	if err := PrimeGsudoCache(); err == nil {
		t.Error("expected an error without gsudo")
	}
}
