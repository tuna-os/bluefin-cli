//go:build !windows

package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/env"
)

func writeShellStub(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureColdbrew_UsesSudoNonInteractiveWhenTerminalOwned(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	writeShellStub(t, dir, "apk", "#!/bin/sh\n")
	writeShellStub(t, dir, "sudo", "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$CALL_LOG\"\n")
	t.Setenv("PATH", dir)
	t.Setenv("CALL_LOG", log)
	defer env.HoldTerminal()()

	// coldbrew stub is intentionally absent, so EnsureColdbrew returns false
	// after running sudo; we only care that sudo received -n.
	if EnsureColdbrew() {
		t.Fatal("EnsureColdbrew() = true without coldbrew on PATH")
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "-n apk add coldbrew" {
		t.Fatalf("sudo args = %q, want %q", got, "-n apk add coldbrew")
	}
}

func TestEnsureColdbrew_AllowsInteractiveSudoOutsideTUI(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	writeShellStub(t, dir, "apk", "#!/bin/sh\n")
	writeShellStub(t, dir, "sudo", "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$CALL_LOG\"\n")
	t.Setenv("PATH", dir)
	t.Setenv("CALL_LOG", log)

	if EnsureColdbrew() {
		t.Fatal("EnsureColdbrew() = true without coldbrew on PATH")
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "apk add coldbrew" {
		t.Fatalf("sudo args = %q, want %q", got, "apk add coldbrew")
	}
}
