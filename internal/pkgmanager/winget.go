package pkgmanager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// wingetRun runs a command with its output on the terminal, and wingetOutput
// runs one and returns its stdout. Tests replace both, so the adapter's
// command lines are checked on every OS.
var (
	wingetRun = func(cmd *exec.Cmd) error {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	wingetOutput = func(cmd *exec.Cmd) ([]byte, error) {
		return cmd.Output()
	}
)

// WindowsExecutable finds name on PATH, then among the links winget keeps in
// %LOCALAPPDATA%\Microsoft\WinGet\Links. That directory holds winget itself
// and the portable tools it installs (gsudo among them), and a session
// started before the install does not have it on PATH yet. It returns "" when
// name is in neither place.
func WindowsExecutable(name string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localAppData == "" {
		return ""
	}
	candidate := filepath.Join(localAppData, "Microsoft", "WinGet", "Links", name+".exe")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

// WingetPath returns the winget executable, or "" when winget is not
// installed.
func WingetPath() string {
	return WindowsExecutable("winget")
}

// wingetCommand builds a winget command. Without a resolved path it still
// names "winget", so the failure surfaces as the command's own error.
func wingetCommand(args ...string) *exec.Cmd {
	path := WingetPath()
	if path == "" {
		path = "winget"
	}
	return exec.Command(path, args...)
}

// WingetInstalled reports whether the package with exactly this id is
// installed.
func WingetInstalled(id string) bool {
	out, err := wingetOutput(wingetCommand("list", "--id", id, "--exact", "--source", "winget", "--accept-source-agreements"))
	if err != nil {
		return false
	}
	return parseWingetListIDs(string(out))[strings.ToLower(id)]
}

// WingetInstalledIDs returns the lower-cased id of every package installed
// from the winget source, from a single `winget list`.
func WingetInstalledIDs() (map[string]bool, error) {
	out, err := wingetOutput(wingetCommand("list", "--source", "winget", "--accept-source-agreements"))
	if err != nil {
		return nil, fmt.Errorf("winget list: %w", err)
	}
	return parseWingetListIDs(string(out)), nil
}

// InstallWinget installs candidate, a winget id or, failing an exact id
// match, a package name. An installed package is left alone. Each install
// runs through gsudo when it is present, so a machine-scope installer gets
// elevation, and without it otherwise. A failed install still counts as
// success when the package is installed afterwards.
func InstallWinget(candidate string) error {
	if WingetInstalled(candidate) {
		return nil
	}
	flags := []string{"--source", "winget", "--accept-source-agreements", "--accept-package-agreements", "--silent"}
	if wingetInstall(append([]string{"--id", candidate, "--exact"}, flags...)) == nil {
		return nil
	}
	if wingetInstall(append([]string{"--name", candidate}, flags...)) == nil {
		return nil
	}
	if WingetInstalled(candidate) {
		return nil
	}
	return fmt.Errorf("winget install failed for %s", candidate)
}

func wingetInstall(args []string) error {
	cmd := wingetCommand(append([]string{"install"}, args...)...)
	if gsudo := WindowsExecutable("gsudo"); gsudo != "" {
		if wingetRun(exec.Command(gsudo, cmd.Args...)) == nil {
			return nil
		}
	}
	return wingetRun(cmd)
}

// parseWingetListIDs reads the Id column of a `winget list` table. The
// column starts where the second header field starts: the header words are
// localized, but the column order is not. Offsets are display cells, not
// bytes, because names are truncated with "…" and may hold wide characters.
// Progress output that winget writes before the table, ending in carriage
// returns, is dropped.
func parseWingetListIDs(out string) map[string]bool {
	ids := map[string]bool{}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	for i := range lines {
		if j := strings.LastIndexByte(lines[i], '\r'); j >= 0 {
			lines[i] = lines[i][j+1:]
		}
	}

	col := -1
	for i := 1; i < len(lines); i++ {
		sep := strings.TrimSpace(lines[i])
		if sep != "" && strings.Trim(sep, "-") == "" {
			col = secondFieldCell(lines[i-1])
			lines = lines[i+1:]
			break
		}
	}
	if col < 0 {
		return ids
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			break
		}
		if fields := strings.Fields(ansi.TruncateLeft(line, col, "")); len(fields) > 0 {
			ids[strings.ToLower(fields[0])] = true
		}
	}
	return ids
}

// secondFieldCell returns the display cell where the second
// whitespace-separated field of header starts, or -1 when it has fewer.
func secondFieldCell(header string) int {
	start := strings.TrimLeft(header, " \t")
	end := strings.IndexAny(start, " \t")
	if end < 0 {
		return -1
	}
	rest := strings.TrimLeft(start[end:], " \t")
	if rest == "" {
		return -1
	}
	return ansi.StringWidth(header[:len(header)-len(rest)])
}
