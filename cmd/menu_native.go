package cmd

// Leftover glue for the in-shell screens; each feature with its own menu or
// form keeps it in <feature>_menu.go. Selection UIs are FormScreens, read-only
// views are TextScreens, and anything that prints (brew installs, toggles with
// output) runs in a RunnerScreen that captures stdout into a log view.

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/tuna-os/bluefin-cli/internal/config"
	"github.com/tuna-os/bluefin-cli/internal/tui/app"
)

// doctorScreenCmd runs the doctor checks in a RunnerScreen (they hit the
// network, so they must not block the render loop).
func doctorScreenCmd() tea.Cmd {
	return app.Push(app.NewRunner("Doctor", func() error {
		report, _ := doctorReport()
		fmt.Println(report)
		return nil
	}))
}

// gameScreen builds the dino runner with a config-persisted high score.
func gameScreen() app.Screen {
	return app.NewGame(config.GetGameHighScore(), func(n int) {
		config.SetGameHighScore(n)
		_ = config.Save()
	})
}
