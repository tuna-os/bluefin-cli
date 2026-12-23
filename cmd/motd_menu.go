package cmd

import (
	tea "charm.land/bubbletea/v2"
	"github.com/tuna-os/bluefin-cli/internal/motd"
	"github.com/tuna-os/bluefin-cli/internal/shell"
	"github.com/tuna-os/bluefin-cli/internal/tui/app"
)

func motdMenuScreen() app.Screen {
	items := func() []app.MenuItem {
		toggle := "Enable MOTD"
		if motdEnabled() {
			toggle = "Disable MOTD"
		}
		return []app.MenuItem{
			{Icon: "🔄", Label: toggle, Value: "toggle", Desc: "Message of the day on new terminals"},
			{Icon: "📰", Label: "Show MOTD", Value: "show", Desc: "Preview today's message"},
		}
	}
	return app.NewMenu("MOTD", nil, items, func(it app.MenuItem) tea.Cmd {
		switch it.Value {
		case "toggle":
			return tea.Sequence(func() tea.Msg {
				enable := !motdEnabled()
				if err := setMotd(enable); err != nil {
					return app.ToastMsg{Text: "Error: " + err.Error(), IsErr: true}
				}
				if enable {
					return app.ToastMsg{Text: "MOTD enabled."}
				}
				return app.ToastMsg{Text: "MOTD disabled."}
			}, app.ReloadTop())
		case "show":
			return app.Push(app.NewRunner("MOTD", motd.Show))
		}
		return nil
	})
}

// motdEnabled reports whether new terminals greet: uwelcome's switch where
// uwelcome is installed, else the login shell's MOTD setting.
func motdEnabled() bool {
	if motd.Uwelcome() {
		return motd.UwelcomeEnabled()
	}
	cfg, err := shell.LoadConfig(currentShellName())
	if err != nil {
		cfg = shell.DefaultConfig(currentShellName())
	}
	return cfg.IsEnabled("Motd")
}

// setMotd turns the greeting on or off where motdEnabled reads it.
func setMotd(enable bool) error {
	if motd.Uwelcome() {
		return motd.SetUwelcome(enable)
	}
	sh := currentShellName()
	cfg, err := shell.LoadConfig(sh)
	if err != nil {
		cfg = shell.DefaultConfig(sh)
	}
	cfg.SetEnabled("Motd", enable)
	return shell.SaveConfig(cfg)
}
