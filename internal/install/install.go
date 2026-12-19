package install

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/tuna-os/bluefin-cli/internal/config"
)

var (
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	infoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	titleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
)

type BundleSpec struct {
	File        string
	Description string
	Path        string // Optional: override default path
}

var bundles = map[string]BundleSpec{
	"ai": {
		File:        "ai-tools.Brewfile",
		Description: "Installs Goose, Codex, Claude Code, and OpenCode.",
	},
	"cli": {
		File:        "cli.Brewfile",
		Description: "Installs GitHub CLI and chezmoi.",
	},
	"cncf": {
		File:        "cncf.Brewfile",
		Description: "Installs tools from the Cloud Native Computing Foundation.",
	},
	"experimental-ide": {
		File:        "experimental-ide.Brewfile",
		Description: "Installs experimental code editors.",
	},
	"fonts": {
		File:        "fonts.Brewfile",
		Description: "Installs Arial, Aptos, Fluent, and OpenDyslexic fonts.",
	},
	"full-desktop": {
		File:        "full-desktop.Brewfile",
		Description: "Installs the applications of the GNOME desktop.",
		Path:        "bluefin/usr/share/ublue-os/homebrew",
	},
	"ide": {
		File:        "ide.Brewfile",
		Description: "Installs VS Code and JetBrains Toolbox.",
	},
	"k8s": {
		File:        "k8s-tools.Brewfile",
		Description: "Installs kubectl, k9s, and kubectx.",
	},
}

func Bundle(nameOrPath string) error {
	return GetInstaller().InstallBundle(nameOrPath)
}

// customBundleDir is where user-defined bundles live.
func customBundleDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "bluefin-cli", "bundles"), nil
}

// CustomBundlePath resolves a user-defined bundle name to its Brewfile.
func CustomBundlePath(name string) (string, error) {
	dir, err := customBundleDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, name+".Brewfile")
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

// CustomBundles lists the user-defined bundle names.
func CustomBundles() []string {
	dir, err := customBundleDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".Brewfile") {
			out = append(out, strings.TrimSuffix(e.Name(), ".Brewfile"))
		}
	}
	sort.Strings(out)
	return out
}

func GetBrewfile(nameOrPath string) (string, func(), error) {
	if strings.Contains(nameOrPath, "/") || strings.Contains(nameOrPath, "\\") {
		if _, err := os.Stat(nameOrPath); os.IsNotExist(err) {
			return "", func() {}, fmt.Errorf("brewfile not found: %s", nameOrPath)
		}
		return nameOrPath, func() {}, nil
	}

	// User-defined bundles: ~/.config/bluefin-cli/bundles/<name>.Brewfile
	// shadow nothing and extend the curated set.
	if p, err := CustomBundlePath(nameOrPath); err == nil {
		return p, func() {}, nil
	}

	bundle, ok := bundles[nameOrPath]
	if !ok {
		names := "ai, cli, cncf, experimental-ide, fonts, full-desktop, ide, k8s, all"
		if custom := CustomBundles(); len(custom) > 0 {
			names += ", " + strings.Join(custom, ", ")
		}
		return "", func() {}, fmt.Errorf("unknown bundle: %s (available: %s)", nameOrPath, names)
	}

	if nameOrPath == "full-desktop" {
		if err := EnsureFlathub(); err != nil {
			return "", func() {}, err
		}
	}

	// Try to use embedded brewfile first
	embeddedPath := "resources/brewfiles/" + bundle.File
	data, err := EmbeddedBrewfiles.ReadFile(embeddedPath)
	if err == nil {
		f, err := os.CreateTemp("", "bluefin-embedded-*.Brewfile")
		if err != nil {
			return "", func() {}, fmt.Errorf("failed to create temp file for embedded bundle: %w", err)
		}
		brewfilePath := f.Name()
		_, writeErr := f.Write(data)
		closeErr := f.Close()
		if writeErr == nil {
			writeErr = closeErr
		}
		if writeErr != nil {
			_ = os.Remove(brewfilePath)
			return "", func() {}, fmt.Errorf("failed to write embedded bundle to disk: %w", writeErr)
		}
		fmt.Println(infoStyle.Render(fmt.Sprintf("📦 Using embedded %s bundle...", nameOrPath)))
		return brewfilePath, func() { _ = os.Remove(brewfilePath) }, nil
	}

	// Fallback to download
	path := config.GetBundlesDefaultPath()
	if bundle.Path != "" {
		path = bundle.Path
	}

	url := fmt.Sprintf("%s/%s/%s", config.GetBundlesBaseURL(), path, bundle.File)
	f, err := os.CreateTemp("", "bluefin-download-*.Brewfile")
	if err != nil {
		return "", func() {}, fmt.Errorf("failed to create temp file for downloaded bundle: %w", err)
	}
	brewfilePath := f.Name()
	_ = f.Close()

	fmt.Println(infoStyle.Render(fmt.Sprintf("⬇️  Downloading %s bundle from %s...", nameOrPath, url)))

	if err := downloadFile(url, brewfilePath); err != nil {
		_ = os.Remove(brewfilePath)
		return "", func() {}, fmt.Errorf("failed to download bundle: %w", err)
	}

	cleanup := func() {
		_ = os.Remove(brewfilePath)
	}

	return brewfilePath, cleanup, nil
}

func MergeBrewfiles(paths []string) (string, func(), error) {
	if len(paths) == 0 {
		return "", func() {}, fmt.Errorf("no brewfiles to merge")
	}

	f, err := os.CreateTemp("", "bluefin-merged-*.Brewfile")
	if err != nil {
		return "", func() {}, err
	}
	mergedPath := f.Name()
	defer func() {
		_ = f.Close()
	}()

	for _, p := range paths {
		content, err := os.ReadFile(p)
		if err != nil {
			_ = os.Remove(mergedPath)
			return "", func() {}, err
		}
		if _, err := f.Write(content); err != nil {
			_ = os.Remove(mergedPath)
			return "", func() {}, err
		}
		if _, err := f.WriteString("\n"); err != nil {
			_ = os.Remove(mergedPath)
			return "", func() {}, err
		}
	}

	cleanup := func() {
		_ = os.Remove(mergedPath)
	}

	return mergedPath, cleanup, nil
}

func CheckBbrew() error {
	_, err := exec.LookPath("bbrew")
	return err
}

func EnsureBbrew() error {
	if err := CheckBbrew(); err == nil {
		return nil
	}

	fmt.Println(infoStyle.Render("🍺 bbrew not found, installing..."))
	cmd := exec.Command("brew", "install", "Valkyrie00/homebrew-bbrew/bbrew")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to install bbrew: %w", err)
	}
	return nil
}

func RunBbrew(brewfilePath string) error {
	cmd := exec.Command("bbrew", "-f", brewfilePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// BundleHelp returns the curated bundles as help text lines, sorted by name.
// The install command and its generated reference use this so a new bundle
// cannot be missing from `bluefin-cli install --help`.
func BundleHelp() string {
	names := make([]string, 0, len(bundles))
	for name := range bundles {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	for i, name := range names {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "- %s: %s", name, bundles[name].Description)
	}
	return b.String()
}

func ListBundles() {
	fmt.Println(titleStyle.Render("📦 Available Bundles"))
	fmt.Println()

	for name, bundle := range bundles {
		fmt.Printf("  %s %s\n",
			lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true).Render(name+":"),
			bundle.Description)
	}

	fmt.Println()
	fmt.Println(infoStyle.Render("Usage:"))
	fmt.Println("  bluefin-cli install <bundle-name>")
	fmt.Println("  bluefin-cli install /path/to/Brewfile")
}

func downloadFile(url, filepath string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download: HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer func() {
		_ = out.Close()
	}()

	_, err = io.Copy(out, resp.Body)
	return err
}

func IsLinux() bool {
	return runtime.GOOS == "linux"
}

func IsGnome() bool {
	xdgCurrentDesktop := os.Getenv("XDG_CURRENT_DESKTOP")
	return strings.Contains(strings.ToUpper(xdgCurrentDesktop), "GNOME")
}

func CheckFlatpak() error {
	_, err := exec.LookPath("flatpak")
	return err
}

func EnsureFlathub() error {
	if err := CheckFlatpak(); err != nil {
		return fmt.Errorf("flatpak not found. Please install flatpak first: https://flatpak.org/setup/")
	}

	cmd := exec.Command("flatpak", "remote-list")
	out, err := cmd.Output()
	if err == nil && strings.Contains(string(out), "flathub") {
		return nil
	}

	fmt.Println(infoStyle.Render("Adding Flathub remote..."))
	addCmd := exec.Command("flatpak", "remote-add", "--if-not-exists", "flathub", "https://dl.flathub.org/repo/flathub.flatpakrepo")
	addCmd.Stdout = os.Stdout
	addCmd.Stderr = os.Stderr
	return addCmd.Run()
}
