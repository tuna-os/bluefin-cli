package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tuna-os/bluefin-cli/internal/doctor"
	doctorrender "github.com/tuna-os/bluefin-cli/internal/doctor/render"
	"github.com/tuna-os/bluefin-cli/internal/shell"
	"github.com/tuna-os/bluefin-cli/internal/tui/app"
)

// diagnose is a seam: tests replace it to exercise reports, such as hard
// failures, that the live probes cannot produce on demand.
var diagnose = doctor.Diagnose

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose common problems with your Bluefin CLI setup",
	Long: `Diagnose common problems with your Bluefin CLI setup.

The exit code is nonzero when a check fails; warnings do not affect it.

--json prints the report on stdout as one JSON document instead of styled
text. It only reports, so it cannot be combined with --fix or --bench.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if bench, _ := cmd.Flags().GetBool("bench"); bench {
			return runBench()
		}
		if fix, _ := cmd.Flags().GetBool("fix"); fix {
			runDoctorFixes()
		}
		var failures int
		if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
			report := diagnose(defaultDoctorOptions())
			if err := doctor.WriteJSON(cmd.OutOrStdout(), report); err != nil {
				return err
			}
			failures = report.Failures
		} else {
			var text string
			text, failures = doctorReport()
			fmt.Println(text)
		}
		if failures > 0 {
			return fmt.Errorf("%d check(s) failed", failures)
		}
		return nil
	},
}

func init() {
	doctorCmd.Flags().Bool("fix", false, "Apply safe automatic fixes before reporting")
	doctorCmd.Flags().Bool("bench", false, "Benchmark interactive shell startup vs a bare shell")
	doctorCmd.Flags().Bool("json", false, "Print the report as JSON")
	doctorCmd.MarkFlagsMutuallyExclusive("json", "fix")
	doctorCmd.MarkFlagsMutuallyExclusive("json", "bench")
	rootCmd.AddCommand(doctorCmd)
	app.Register(app.Action{
		ID: "doctor", Icon: "🩺", Label: "Doctor", Section: "Home",
		Do: doctorScreenCmd,
	})
}

func defaultDoctorOptions() doctor.Options {
	return doctor.Options{
		CurrentShell: shell.ActiveName(),
		Version:      version,
	}
}

// runDoctorFixes applies the remediations that are safe to automate:
// enabling shell integration and installing missing managed tools.
func runDoctorFixes() {
	doctor.RunFixes(doctor.FixOptions{
		CurrentShell: shell.ActiveName(),
	})
}

// runBench measures interactive shell startup with the current rc files
// against a bare --norc baseline.
func runBench() error {
	res, err := doctor.RunBench(doctor.BenchOptions{
		Shell: shell.ActiveName(),
	})
	if err != nil {
		return err
	}
	fmt.Print(doctorrender.BenchText(res))
	return nil
}

// doctorReport runs all checks and formats the results for terminal output;
// failures counts hard failures (warnings excluded).
func doctorReport() (string, int) {
	report := diagnose(defaultDoctorOptions())
	return doctorrender.ReportText(report), report.Failures
}
