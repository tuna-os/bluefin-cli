package pkgmanager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Process access for the winget adapter, replaced by stubs in tests.
var (
	wingetLookPath = exec.LookPath
	wingetRun      = run
	wingetOutput   = func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).Output()
	}
)

// DetectWinget returns the path of the winget executable, or "" when winget
// is not installed.
func DetectWinget() string {
	return resolveWindowsExecutable("winget")
}

// resolveWindowsExecutable looks on PATH, then in the directory where winget
// links the commands it installs. That directory is missing from the PATH of a
// process that started before the first link was made.
func resolveWindowsExecutable(name string) string {
	if path, err := wingetLookPath(name); err == nil {
		return path
	}

	localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localAppData != "" {
		candidate := filepath.Join(localAppData, "Microsoft", "WinGet", "Links", name+".exe")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}

	return ""
}

// WingetInstalled reports whether the package with exactly this id is
// installed from the winget source.
func WingetInstalled(id string) bool {
	return wingetListed(id, "--source", "winget")
}

// WingetInstalledAnySource is WingetInstalled for every configured source, so
// it also finds Microsoft Store packages.
func WingetInstalledAnySource(id string) bool {
	return wingetListed(id)
}

func wingetListed(id string, source ...string) bool {
	ids, err := listWinget(append([]string{"--id", id, "--exact"}, source...)...)
	return err == nil && ids[strings.ToLower(id)]
}

// InstalledWingetIDs returns the lowercased ids of all installed winget
// packages from a single `winget list` call.
func InstalledWingetIDs() (map[string]bool, error) {
	return listWinget("--source", "winget")
}

func listWinget(filter ...string) (map[string]bool, error) {
	winget := DetectWinget()
	if winget == "" {
		return nil, fmt.Errorf("winget not found")
	}

	args := append([]string{"list"}, filter...)
	args = append(args, "--accept-source-agreements")
	out, err := wingetOutput(winget, args...)
	if err != nil {
		return nil, fmt.Errorf("winget list: %w", err)
	}

	ids := make(map[string]bool)
	for _, pkg := range ParseWingetTable(string(out)) {
		ids[strings.ToLower(pkg.ID)] = true
	}
	return ids, nil
}

// InstallWinget installs one package, given its id or its name. It does
// nothing when the id is already installed.
func InstallWinget(candidate string) error {
	winget := DetectWinget()
	if winget == "" {
		return fmt.Errorf("winget not found")
	}
	if WingetInstalled(candidate) {
		return nil
	}

	for _, selector := range [][]string{{"--id", candidate, "--exact"}, {"--name", candidate}} {
		args := append([]string{"install"}, selector...)
		args = append(args, "--source", "winget", "--accept-source-agreements", "--accept-package-agreements", "--silent")
		if err := runWithOptionalGsudo(winget, args...); err == nil {
			return nil
		}
	}

	// winget also exits non-zero for results that leave the package installed.
	if WingetInstalled(candidate) {
		return nil
	}
	return fmt.Errorf("winget install failed for %s", candidate)
}

// runWithOptionalGsudo runs elevated when gsudo is present, and plain when it
// is not or when the elevated run fails.
func runWithOptionalGsudo(name string, args ...string) error {
	if gsudo := resolveWindowsExecutable("gsudo"); gsudo != "" {
		if err := wingetRun(gsudo, append([]string{name}, args...)...); err == nil {
			return nil
		}
	}
	return wingetRun(name, args...)
}

// PrimeGsudoCache starts a gsudo credentials cache, so that a series of
// installs asks for elevation once.
func PrimeGsudoCache() error {
	gsudo := resolveWindowsExecutable("gsudo")
	if gsudo == "" {
		return fmt.Errorf("gsudo not found")
	}
	return wingetRun(gsudo, "cache", "on")
}

// WingetPackage is one row of a winget result table.
type WingetPackage struct {
	Name string
	ID   string
}

// ParseWingetTable reads the fixed-width table that `winget list` and `winget
// search` print, using the header's column offsets (names can contain spaces,
// so whitespace splitting fails). The offsets are terminal columns, not bytes:
// winget pads by display width, so a multibyte name shifts the bytes of the
// columns after it.
//
// The header is the line above the dashed rule. Its labels are localized, so
// when none of them is "Id" the second column is used, which is where winget
// puts the id.
func ParseWingetTable(raw string) []WingetPackage {
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		// winget draws its progress spinner with carriage returns on the line
		// that the header is then printed over.
		line = strings.TrimRight(line, "\r")
		lines[i] = line[strings.LastIndex(line, "\r")+1:]
	}

	idStart, idEnd := -1, -1
	var out []WingetPackage
	for i, line := range lines {
		if isWingetRule(line) {
			continue
		}
		if i+1 < len(lines) && isWingetRule(lines[i+1]) {
			idStart, idEnd = wingetIDColumn(line)
			continue
		}
		if idStart < 0 {
			continue
		}
		name, rest := splitAtColumn(line, idStart)
		if idEnd > idStart {
			rest, _ = splitAtColumn(rest, idEnd-idStart)
		}
		name, id := strings.TrimSpace(name), strings.TrimSpace(rest)
		if id == "" || strings.Contains(id, " ") {
			continue
		}
		out = append(out, WingetPackage{Name: name, ID: id})
	}
	return out
}

func isWingetRule(line string) bool {
	return strings.HasPrefix(line, "---")
}

// wingetIDColumn returns the terminal columns where the id column starts and
// where the next one starts. Either is -1 when there is no such column.
func wingetIDColumn(header string) (start, end int) {
	labels := strings.Fields(header)
	if len(labels) < 2 {
		return -1, -1
	}

	idLabel := 1
	for i, label := range labels {
		if i > 0 && strings.EqualFold(label, "Id") {
			idLabel = i
			break
		}
	}

	start, end = -1, -1
	offset := 0
	for i, label := range labels {
		offset += strings.Index(header[offset:], label)
		switch i {
		case idLabel:
			start = ansi.StringWidth(header[:offset])
		case idLabel + 1:
			end = ansi.StringWidth(header[:offset])
		}
		offset += len(label)
	}
	return start, end
}

// splitAtColumn splits s at a terminal column. Double-width characters count
// as two columns, and a character is never cut in half.
func splitAtColumn(s string, column int) (before, after string) {
	offset := 0
	for offset < len(s) {
		cluster, width := ansi.FirstGraphemeCluster(s[offset:], ansi.GraphemeWidth)
		if width > column {
			break
		}
		column -= width
		offset += len(cluster)
	}
	return s[:offset], s[offset:]
}
