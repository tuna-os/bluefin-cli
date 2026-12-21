//go:build extra

package cmd

import (
	"os"
	"reflect"
	"runtime"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/sunset"
)

// TestSunsetCommand_HasSubcommands verifies the extra-build sunset command
// and its setup subcommand are wired into the root command tree.
func TestSunsetCommand_HasSubcommands(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"sunset"})
	if err != nil || cmd == rootCmd {
		t.Fatal("sunset command not found")
	}
	sub, _, err := cmd.Find([]string{"setup"})
	if err != nil || sub == cmd || sub == nil {
		t.Error("missing sunset subcommand 'setup'")
	}
}

func TestRunSunsetSetupFlow_WSL(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("WSL detection is only available on Linux")
	}

	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	originalArgs := os.Args
	os.Args = []string{"bluefin-cli"}
	t.Cleanup(func() { os.Args = originalArgs })

	originalDelegate := delegateSunsetToWindowsCLI
	var delegatedArgs []string
	delegateSunsetToWindowsCLI = func(args []string, _ sunset.RunnerIO, _ sunset.Reporter) error {
		delegatedArgs = args
		return nil
	}
	t.Cleanup(func() { delegateSunsetToWindowsCLI = originalDelegate })

	if err := RunSunsetSetupFlow(); err != nil {
		t.Fatalf("RunSunsetSetupFlow() = %v, want nil", err)
	}
	if want := []string{"sunset", "setup"}; !reflect.DeepEqual(delegatedArgs, want) {
		t.Errorf("delegated args = %v, want %v", delegatedArgs, want)
	}
}

func TestSunsetCommand_WSLWithBareArgs(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("WSL detection is only available on Linux")
	}

	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	originalArgs := os.Args
	os.Args = []string{"bluefin-cli"}
	t.Cleanup(func() { os.Args = originalArgs })

	originalDelegate := delegateSunsetToWindowsCLI
	var delegatedArgs []string
	delegateSunsetToWindowsCLI = func(args []string, _ sunset.RunnerIO, _ sunset.Reporter) error {
		delegatedArgs = args
		return nil
	}
	t.Cleanup(func() { delegateSunsetToWindowsCLI = originalDelegate })

	if err := sunsetCmd.RunE(sunsetCmd, nil); err != nil {
		t.Fatalf("sunsetCmd.RunE() = %v, want nil", err)
	}
	if want := []string{"sunset"}; !reflect.DeepEqual(delegatedArgs, want) {
		t.Errorf("delegated args = %v, want %v", delegatedArgs, want)
	}
}
