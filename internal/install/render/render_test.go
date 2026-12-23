package render

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/tuna-os/bluefin-cli/internal/install"
)

func TestBundleListText(t *testing.T) {
	got := ansi.Strip(BundleListText([]install.BundleInfo{
		{Name: "ai", Description: "Agents."},
		{Name: "cli", Description: "Essentials."},
	}))
	want := `📦 Available Bundles

  ai: Agents.
  cli: Essentials.

Usage:
  bluefin-cli install <bundle-name>
  bluefin-cli install /path/to/Brewfile
`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
