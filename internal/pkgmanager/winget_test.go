package pkgmanager

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A `winget list` as a redirected winget prints it: spinner frames ending in
// carriage returns before the header, a name truncated with "…", a name of
// wide characters, and a footer after the table.
const wingetListOutput = "   - \r   \\ \r" +
	"Name                        Id                          Version   Available Source\r\n" +
	"-----------------------------------------------------------------------------------\r\n" +
	"Git                         Git.Git                     2.47.1              winget\r\n" +
	"Microsoft Visual Studio Co… Microsoft.VisualStudioCode  1.96.0    1.96.2    winget\r\n" +
	"微信                        Tencent.WeChat              3.9.12              winget\r\n" +
	"\r\n" +
	"1 upgrades available.\r\n"

func TestParseWingetListIDsReadsOnlyTheIDColumn(t *testing.T) {
	ids := parseWingetListIDs(wingetListOutput)

	got := make([]string, 0, len(ids))
	for id := range ids {
		got = append(got, id)
	}
	slices.Sort(got)
	want := []string{"git.git", "microsoft.visualstudiocode", "tencent.wechat"}
	if !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

func TestParseWingetListIDsLocalizedHeader(t *testing.T) {
	out := "Name           ID             Version\n" +
		"--------------------------------------\n" +
		"Starship       Starship.Starship  1.21.1\n"
	if ids := parseWingetListIDs(out); !ids["starship.starship"] || len(ids) != 1 {
		t.Fatalf("ids = %v, want only starship.starship", ids)
	}
}

func TestParseWingetListIDsNoTable(t *testing.T) {
	if ids := parseWingetListIDs("No installed package found matching input criteria.\r\n"); len(ids) != 0 {
		t.Fatalf("ids = %v, want none", ids)
	}
}

// wingetLinks puts empty executables under a fresh
// %LOCALAPPDATA%\Microsoft\WinGet\Links, with nothing on PATH, and returns
// the links directory.
func wingetLinks(t *testing.T, names ...string) string {
	t.Helper()
	localAppData := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	t.Setenv("LOCALAPPDATA", localAppData)
	links := filepath.Join(localAppData, "Microsoft", "WinGet", "Links")
	if err := os.MkdirAll(links, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(links, name+".exe"), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return links
}

func TestWindowsExecutableFallsBackToWingetLinks(t *testing.T) {
	links := wingetLinks(t, "winget")

	if got, want := WingetPath(), filepath.Join(links, "winget.exe"); got != want {
		t.Fatalf("WingetPath() = %q, want %q", got, want)
	}
	if got := WindowsExecutable("gsudo"); got != "" {
		t.Fatalf("WindowsExecutable(gsudo) = %q, want empty", got)
	}
}

// stubWinget replaces the command runners. list answers every `list`
// call in turn (an empty string fails the call); run decides whether a run
// command succeeds. It returns the recorded argv of every command.
func stubWinget(t *testing.T, list []string, run func(args []string) bool) *[][]string {
	t.Helper()
	origRun, origOutput := wingetRun, wingetOutput
	t.Cleanup(func() { wingetRun, wingetOutput = origRun, origOutput })

	calls := &[][]string{}
	wingetOutput = func(cmd *exec.Cmd) ([]byte, error) {
		*calls = append(*calls, cmd.Args)
		if len(list) == 0 || list[0] == "" {
			list = list[min(1, len(list)):]
			return nil, errors.New("exit status 1")
		}
		out := list[0]
		list = list[1:]
		return []byte(out), nil
	}
	wingetRun = func(cmd *exec.Cmd) error {
		*calls = append(*calls, cmd.Args)
		if run(cmd.Args) {
			return nil
		}
		return errors.New("exit status 1")
	}
	return calls
}

func joined(calls [][]string, links string) []string {
	out := make([]string, len(calls))
	for i, c := range calls {
		out[i] = strings.ReplaceAll(strings.Join(c, " "), links+string(filepath.Separator), "")
	}
	return out
}

func TestInstallWingetSkipsInstalledPackage(t *testing.T) {
	links := wingetLinks(t, "winget")
	calls := stubWinget(t, []string{wingetListOutput}, func([]string) bool {
		t.Error("installed package was installed again")
		return false
	})

	if err := InstallWinget("Git.Git"); err != nil {
		t.Fatal(err)
	}
	want := []string{"winget.exe list --id Git.Git --exact --source winget --accept-source-agreements"}
	if got := joined(*calls, links); !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}

func TestInstallWingetElevatesThroughGsudo(t *testing.T) {
	links := wingetLinks(t, "winget", "gsudo")
	calls := stubWinget(t, nil, func([]string) bool { return true })

	if err := InstallWinget("Starship.Starship"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"winget.exe list --id Starship.Starship --exact --source winget --accept-source-agreements",
		"gsudo.exe winget.exe install --id Starship.Starship --exact --source winget --accept-source-agreements --accept-package-agreements --silent",
	}
	if got := joined(*calls, links); !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}

// Every install attempt fails: gsudo then plain winget, by id then by
// name. A package found installed afterwards still counts.
func TestInstallWingetFallbacksThenRechecks(t *testing.T) {
	links := wingetLinks(t, "winget", "gsudo")
	calls := stubWinget(t, []string{"", wingetListOutput}, func([]string) bool { return false })

	if err := InstallWinget("git.git"); err != nil {
		t.Fatal(err)
	}
	flags := " --source winget --accept-source-agreements --accept-package-agreements --silent"
	want := []string{
		"winget.exe list --id git.git --exact --source winget --accept-source-agreements",
		"gsudo.exe winget.exe install --id git.git --exact" + flags,
		"winget.exe install --id git.git --exact" + flags,
		"gsudo.exe winget.exe install --name git.git" + flags,
		"winget.exe install --name git.git" + flags,
		"winget.exe list --id git.git --exact --source winget --accept-source-agreements",
	}
	if got := joined(*calls, links); !slices.Equal(got, want) {
		t.Fatalf("calls = %q\nwant %q", got, want)
	}
}

func TestInstallWingetFailsWhenNothingInstalls(t *testing.T) {
	wingetLinks(t, "winget")
	stubWinget(t, nil, func([]string) bool { return false })

	if err := InstallWinget("Nope.Nope"); err == nil {
		t.Fatal("InstallWinget succeeded with every install failing")
	}
}

func TestWingetInstalledIDsUsesOneList(t *testing.T) {
	links := wingetLinks(t, "winget")
	calls := stubWinget(t, []string{wingetListOutput}, func([]string) bool { return false })

	ids, err := WingetInstalledIDs()
	if err != nil {
		t.Fatal(err)
	}
	if !ids["microsoft.visualstudiocode"] || ids["git"] || ids["2.47.1"] {
		t.Fatalf("ids = %v", ids)
	}
	want := []string{"winget.exe list --source winget --accept-source-agreements"}
	if got := joined(*calls, links); !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}
