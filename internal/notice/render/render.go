// Package render formats notices from domain packages for terminal output.
package render

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"github.com/tuna-os/bluefin-cli/internal/notice"
)

var (
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	infoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	spinnerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("13"))

	spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
)

// Text formats a notice, without a trailing newline.
func Text(n notice.Notice) string {
	switch n.Kind {
	case notice.Info:
		return infoStyle.Render(n.Text)
	case notice.Success:
		return successStyle.Render("✓ " + n.Text)
	case notice.Error:
		return errorStyle.Render(n.Text)
	case notice.Warning:
		return errorStyle.Render("⚠ " + n.Text)
	case notice.Download:
		return infoStyle.Render("⬇️  " + n.Text)
	case notice.Bundle:
		return infoStyle.Render("📦 " + n.Text)
	case notice.Skipped:
		return infoStyle.Render("⊘ " + n.Text)
	case notice.Missing:
		return errorStyle.Render("✗ " + n.Text)
	case notice.Item:
		return "  - " + n.Text
	case notice.ItemOK:
		return successStyle.Render("  ✓ " + n.Text)
	case notice.ItemFailed:
		return errorStyle.Render("  ✗ " + n.Text)
	case notice.Busy:
		return infoStyle.Render(n.Text) + "..."
	case notice.Diagnostic:
		return "bluefin-cli: " + n.Text
	default:
		return n.Text
	}
}

// Printer writes notices to the terminal, animating consecutive Busy notices
// as a spinner on one line. The zero value is ready to use.
type Printer struct {
	frame int // Busy notices drawn on the current line
}

// Print writes n to stdout, or to stderr for a Diagnostic.
func (p *Printer) Print(stdout, stderr io.Writer, n notice.Notice) {
	if n.Kind == notice.Diagnostic {
		_, _ = fmt.Fprintln(stderr, Text(n))
		return
	}
	if n.Kind == notice.Busy {
		frame := spinnerFrames[p.frame%len(spinnerFrames)]
		_, _ = fmt.Fprintf(stdout, "\r%s %s", spinnerStyle.Render(frame), Text(n))
		p.frame++
		return
	}
	if p.frame > 0 {
		_, _ = fmt.Fprint(stdout, "\r\033[K") // clear the spinner line
		p.frame = 0
	}
	_, _ = fmt.Fprintln(stdout, Text(n))
}
