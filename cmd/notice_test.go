package cmd

import (
	"strings"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/notice"
)

// app.RunnerScreen captures a task by swapping os.Stdout, so the sink must
// look it up for every notice rather than keep the one from startup.
func TestNoticesFollowSwappedStdout(t *testing.T) {
	out, err := captureInitCommandOutput(t, func() error {
		notice.Emit(notice.Success, "installed")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "✓ installed") {
		t.Fatalf("captured %q", out)
	}
}
