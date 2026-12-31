package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// ConfiguredTerminal holds a detected terminal and its font-ready status.
type ConfiguredTerminal struct {
	Name      string // e.g. "Alacritty", "Kitty", "Windows Terminal"
	ConfigDir string // directory containing config (empty if not found)
	IsReady   bool   // true if the terminal has a config we can safely edit
}

// DetectTerminals returns terminals found on this system whose configs
// we can safely update with a Nerd Font.
func DetectTerminals() []ConfiguredTerminal {
	var out []ConfiguredTerminal
	out = append(out, detectPlatformTerminals()...)

	// Cross-platform terminals
	home, _ := os.UserHomeDir()
	if home == "" {
		return out
	}

	// Ghostty — already handled by WriteGhosttyConfig, but listed here
	// so the fonts flow can update its font-family.
	if dir, err := ghosttyConfigDir(); err == nil {
		if _, err := os.Stat(dir); err == nil {
			out = append(out, ConfiguredTerminal{
				Name: "Ghostty", ConfigDir: dir, IsReady: true,
			})
		}
	}

	// Alacritty
	ad := filepath.Join(home, ".config", "alacritty")
	if fi, err := os.Stat(filepath.Join(ad, "alacritty.toml")); err == nil && !fi.IsDir() {
		out = append(out, ConfiguredTerminal{
			Name: "Alacritty", ConfigDir: ad, IsReady: true,
		})
	}

	// Kitty
	kd := filepath.Join(home, ".config", "kitty")
	if fi, err := os.Stat(filepath.Join(kd, "kitty.conf")); err == nil && !fi.IsDir() {
		out = append(out, ConfiguredTerminal{
			Name: "Kitty", ConfigDir: kd, IsReady: true,
		})
	}

	// WezTerm — config lives at ~/.wezterm.lua
	if _, err := os.Stat(filepath.Join(home, ".wezterm.lua")); err == nil {
		out = append(out, ConfiguredTerminal{
			Name: "WezTerm", ConfigDir: home, IsReady: true,
		})
	}

	return out
}

// SetTerminalFont updates the given terminal's config to use the provided
// font family. It returns a human-readable summary of what was done.
func SetTerminalFont(term ConfiguredTerminal, fontFamily string) error {
	switch term.Name {
	case "Ghostty":
		return updateGhosttyFont(fontFamily)
	case "Alacritty":
		return updateAlacrittyFont(term.ConfigDir, fontFamily)
	case "Kitty":
		return updateKittyFont(term.ConfigDir, fontFamily)
	case "WezTerm":
		return updateWezTermFont(term.ConfigDir, fontFamily)
	default:
		return setPlatformTerminalFont(term, fontFamily)
	}
}

// --- Ghostty -----------------------------------------------------------

func updateGhosttyFont(family string) error {
	dir, err := ghosttyConfigDir()
	if err != nil {
		return err
	}
	cfgPath := filepath.Join(dir, "config")

	existing, err := os.ReadFile(cfgPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	content := string(existing)
	// Remove existing managed block if any
	content = stripGhosttyManagedBlock(content)
	content = strings.TrimRight(content, "\n")

	var block strings.Builder
	block.WriteString(markerStart + "\n")
	block.WriteString("theme = light:catppuccin-latte,dark:catppuccin-mocha\n")
	block.WriteString("window-padding-x = 8\nwindow-padding-y = 8\n")
	block.WriteString("cursor-style = block\n")
	fmt.Fprintf(&block, "font-family = %s\n", family)
	block.WriteString(markerEnd + "\n")

	if content != "" {
		content += "\n\n"
	}
	content += block.String()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("Ghostty font set to %q in %s\n", family, cfgPath)
	return nil
}

// --- Alacritty ---------------------------------------------------------

func updateAlacrittyFont(configDir, family string) error {
	cfgPath := filepath.Join(configDir, "alacritty.toml")
	existing, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}

	content := setAlacrittyFontFamily(string(existing), family)

	// The edit is line based, so check the result before touching the file:
	// a layout it cannot handle must not be reported as success.
	var cfg struct {
		Font struct {
			Family any `toml:"family"`
			Normal struct {
				Family string `toml:"family"`
			} `toml:"normal"`
		} `toml:"font"`
	}
	if err := toml.Unmarshal([]byte(content), &cfg); err != nil ||
		cfg.Font.Family != nil || cfg.Font.Normal.Family != family {
		return fmt.Errorf("cannot update %s automatically; set font.normal.family to %q by hand", cfgPath, family)
	}

	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("Alacritty font set to %q in %s\n", family, cfgPath)
	return nil
}

var (
	tomlHeaderRe = regexp.MustCompile(`^\s*\[+([^\[\]]+)\]+\s*(#.*)?$`)
	tomlKeyRe    = regexp.MustCompile(`^(\s*)([\w."' \t-]+?)\s*=\s*(.*)$`)
	tomlStringRe = regexp.MustCompile(`"(\\.|[^"\\])*"|'[^']*'`)
	inlineFamily = regexp.MustCompile(`([{,]\s*family\s*=\s*)("(\\.|[^"\\])*"|'[^']*')`)
)

// tomlPath normalizes a (possibly dotted or quoted) TOML key.
func tomlPath(key string) string {
	parts := strings.Split(key, ".")
	for i, p := range parts {
		parts[i] = strings.Trim(strings.TrimSpace(p), `"'`)
	}
	return strings.Join(parts, ".")
}

// setAlacrittyFontFamily sets font.normal.family, preserving the rest of the
// file. It also drops the font.family key that earlier versions wrote, which
// Alacritty does not know.
func setAlacrittyFontFamily(content, family string) string {
	value := fmt.Sprintf("%q", family)
	eol := ""
	if strings.Contains(content, "\r\n") {
		eol = "\r"
	}

	var out []string
	table := ""
	found := false
	insertAt, insertLine := -1, ""
	for _, line := range strings.Split(content, "\n") {
		if m := tomlHeaderRe.FindStringSubmatch(line); m != nil {
			table = tomlPath(m[1])
			out = append(out, line)
			if table == "font.normal" {
				insertAt, insertLine = len(out), "family = "+value
			}
			continue
		}
		m := tomlKeyRe.FindStringSubmatchIndex(line)
		if m == nil {
			out = append(out, line)
			continue
		}
		key := line[m[4]:m[5]]
		path := tomlPath(key)
		if table != "" {
			path = table + "." + path
		}
		head, val := line[:m[6]], line[m[6]:]
		switch {
		case path == "font.family":
			continue
		case path == "font.normal.family":
			if loc := tomlStringRe.FindStringIndex(val); loc != nil {
				line = head + val[:loc[0]] + value + val[loc[1]:]
				found = true
			}
		case path == "font.normal" && strings.HasPrefix(val, "{"):
			if loc := inlineFamily.FindStringSubmatchIndex(val); loc != nil {
				val = val[:loc[4]] + value + val[loc[5]:]
			} else if rest := strings.TrimSpace(val[1:]); strings.HasPrefix(rest, "}") {
				val = "{ family = " + value + " " + rest
			} else {
				val = "{ family = " + value + ", " + rest + eol
			}
			line = head + val
			found = true
		case strings.HasPrefix(path, "font.normal.") && insertAt < 0:
			// Dotted keys define the table, so add a sibling rather than a header.
			prefix := key[:strings.LastIndex(key, ".")+1]
			insertAt, insertLine = len(out), line[m[2]:m[3]]+prefix+"family = "+value
		}
		out = append(out, line)
	}

	switch {
	case found:
	case insertAt >= 0:
		out = slices.Insert(out, insertAt, insertLine+eol)
	default:
		return strings.TrimRight(strings.Join(out, "\n"), "\r\n") + eol + "\n" + eol + "\n[font.normal]" + eol + "\nfamily = " + value + eol + "\n"
	}
	return strings.Join(out, "\n")
}

// --- Kitty -------------------------------------------------------------

func updateKittyFont(configDir, family string) error {
	cfgPath := filepath.Join(configDir, "kitty.conf")
	existing, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}

	content := string(existing)
	newLine := fmt.Sprintf("font_family %s", family)

	if hasActiveKey(content, "font_family") {
		content = replaceKeyLine(content, "font_family", newLine)
	} else {
		content = strings.TrimRight(content, "\n") + "\n" + newLine + "\n"
	}

	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("Kitty font set to %q in %s\n", family, cfgPath)
	return nil
}

// --- WezTerm -----------------------------------------------------------

func updateWezTermFont(configDir, family string) error {
	cfgPath := filepath.Join(configDir, ".wezterm.lua")
	existing, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}

	content := string(existing)
	newLine := fmt.Sprintf("config.font = wezterm.font '%s'", family)

	// Match config.font = ... but not config.font_size etc.
	fontKey := "config.font "
	if hasActiveKey(content, fontKey) {
		content = replaceKeyLine(content, fontKey, newLine)
	} else if hasActiveKey(content, "config.font=") {
		content = replaceKeyLine(content, "config.font=", newLine)
	} else {
		// Insert before the return config line
		insertBefore := "\nreturn config"
		if idx := strings.Index(content, insertBefore); idx >= 0 {
			content = content[:idx] + "\n" + newLine + content[idx:]
		} else {
			content = strings.TrimRight(content, "\n") + "\n" + newLine + "\n"
		}
	}

	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("WezTerm font set to %q in %s\n", family, cfgPath)
	return nil
}

// --- helpers -----------------------------------------------------------

// hasActiveKey reports whether a line in content starts with 'key', i.e.
// whether replaceKeyLine has something to replace. Commented lines don't count.
func hasActiveKey(content, key string) bool {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), key) {
			return true
		}
	}
	return false
}

// replaceKeyLine replaces lines starting with 'key' in content with newLine.
func replaceKeyLine(content, key, newLine string) string {
	lines := strings.Split(content, "\n")
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, key) {
			// Preserve leading whitespace
			lead := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			out = append(out, lead+newLine)
		} else {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
