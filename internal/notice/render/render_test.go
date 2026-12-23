package render

import (
	"bytes"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/tuna-os/bluefin-cli/internal/notice"
)

func TestTextMarksEachKind(t *testing.T) {
	for kind, want := range map[notice.Kind]string{
		notice.Plain:      "x",
		notice.Info:       "x",
		notice.Success:    "✓ x",
		notice.Error:      "x",
		notice.Warning:    "⚠ x",
		notice.Download:   "⬇️  x",
		notice.Bundle:     "📦 x",
		notice.Skipped:    "⊘ x",
		notice.Missing:    "✗ x",
		notice.Item:       "  - x",
		notice.ItemOK:     "  ✓ x",
		notice.ItemFailed: "  ✗ x",
		notice.Busy:       "x...",
		notice.Diagnostic: "bluefin-cli: x",
	} {
		if got := ansi.Strip(Text(notice.Notice{Kind: kind, Text: "x"})); got != want {
			t.Errorf("kind %d: got %q, want %q", kind, got, want)
		}
	}
}

// `bluefin-cli init` output is evaluated by the shell, so a diagnostic on
// stdout would be run as a command.
func TestPrintKeepsDiagnosticsOffStdout(t *testing.T) {
	var out, errOut bytes.Buffer
	var p Printer
	p.Print(&out, &errOut, notice.Notice{Kind: notice.Diagnostic, Text: "careful"})
	if out.Len() != 0 || errOut.String() != "bluefin-cli: careful\n" {
		t.Fatalf("stdout = %q, stderr = %q", out.String(), errOut.String())
	}
}

func TestPrintAnimatesBusyThenClearsTheLine(t *testing.T) {
	var out, errOut bytes.Buffer
	var p Printer
	for _, n := range []notice.Notice{
		{Kind: notice.Busy, Text: "Installing a"},
		{Kind: notice.Busy, Text: "Installing a"},
		{Kind: notice.Success, Text: "done"},
		{Kind: notice.Plain},
	} {
		p.Print(&out, &errOut, n)
	}
	// ansi.Strip drops the erase sequence but keeps the carriage returns.
	want := "\r⠋ Installing a...\r⠙ Installing a...\r✓ done\n\n"
	if got := ansi.Strip(out.String()); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !bytes.Contains(out.Bytes(), []byte("\r\033[K")) {
		t.Fatalf("spinner line not cleared: %q", out.String())
	}
}
