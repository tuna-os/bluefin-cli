// Package render formats install data for terminal output.
package render

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/tuna-os/bluefin-cli/internal/install"
)

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	nameStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	infoStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
)

// BundleListText formats the curated bundles and how to install them.
func BundleListText(bundles []install.BundleInfo) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("📦 Available Bundles") + "\n\n")
	for _, bundle := range bundles {
		fmt.Fprintf(&b, "  %s %s\n", nameStyle.Render(bundle.Name+":"), bundle.Description)
	}
	b.WriteString("\n" + infoStyle.Render("Usage:") + "\n")
	b.WriteString("  bluefin-cli install <bundle-name>\n")
	b.WriteString("  bluefin-cli install /path/to/Brewfile\n")
	return b.String()
}
