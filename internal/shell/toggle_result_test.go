package shell

import (
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/notice"
)

func TestToggleReportsResult(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	// Everything disabled, so enabling the shell installs nothing.
	cfg := Config{}
	for _, tool := range Tools {
		cfg.SetEnabled(tool.Name, false)
	}
	cfg.SetEnabled("Motd", false)
	if err := SaveConfig(&cfg); err != nil {
		t.Fatal(err)
	}

	var got []notice.Notice
	previous := notice.SetSink(func(n notice.Notice) { got = append(got, n) })
	t.Cleanup(func() { notice.SetSink(previous) })

	for _, step := range []struct {
		enable bool
		want   notice.Notice
	}{
		{false, notice.Notice{Kind: notice.Info, Text: "bash is already disabled for bash"}},
		{true, notice.Notice{Kind: notice.Success, Text: "Enabled shell experience for bash"}},
		{true, notice.Notice{Kind: notice.Info, Text: "bash is already enabled for bash"}},
		{false, notice.Notice{Kind: notice.Success, Text: "Disabled shell experience for bash"}},
	} {
		got = nil
		if err := Toggle("bash", step.enable); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0] != step.want {
			t.Errorf("Toggle(bash, %v) reported %+v, want %+v", step.enable, got, step.want)
		}
	}
}
