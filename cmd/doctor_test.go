package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/doctor"
)

// Individual probes are covered in internal/doctor; this only checks the
// cmd-level wiring renders a report.
func TestDoctorReport_ProducesOutput(t *testing.T) {
	report, failures := doctorReport()
	if report == "" {
		t.Error("expected non-empty report text")
	}
	if failures < 0 {
		t.Error("failures count should never be negative")
	}
	if failures == 0 && !strings.Contains(report, "All checks passed") {
		t.Error("zero failures should render the all-clear message")
	}
}

// TestDoctorProcessHelper is not a test of its own: re-executed by the tests
// below, it runs the real root command with a fixed report. No live probe can
// produce a hard failure on demand, so the failing case needs one injected.
func TestDoctorProcessHelper(t *testing.T) {
	kind := os.Getenv("BLUEFIN_TEST_DOCTOR")
	if kind == "" {
		return
	}
	check := doctor.CheckResult{Name: "probe"}
	report := doctor.Report{}
	switch kind {
	case "healthy":
		check.OK = true
	case "warning":
		check.Warn, check.Note = true, "a hint"
	case "failed":
		check.Note = "broken"
		report.Failures = 1
	default:
		panic("unknown doctor report kind")
	}
	report.Checks = []doctor.CheckResult{check}
	diagnose = func(doctor.Options) doctor.Report { return report }

	rootCmd.SetArgs(strings.Fields(os.Getenv("BLUEFIN_TEST_DOCTOR_ARGS")))
	if Execute() != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func runDoctorProcess(t *testing.T, kind, args string) (stdout, stderr string, exit int) {
	t.Helper()
	home := t.TempDir()
	c := exec.Command(os.Args[0], "-test.run=^TestDoctorProcessHelper$")
	c.Env = append(os.Environ(),
		"BLUEFIN_TEST_DOCTOR="+kind, "BLUEFIN_TEST_DOCTOR_ARGS="+args,
		"HOME="+home, "USERPROFILE="+home, "BLUEFIN_DISABLE_COUNTME=1")
	var out, errOut bytes.Buffer
	c.Stdout, c.Stderr = &out, &errOut
	if err := c.Run(); err != nil && c.ProcessState == nil {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), c.ProcessState.ExitCode()
}

func TestDoctorJSON_OutputAndExitCode(t *testing.T) {
	for _, tc := range []struct {
		kind           string
		exit, failures int
	}{
		{"healthy", 0, 0},
		{"warning", 0, 0},
		{"failed", 1, 1},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			stdout, stderr, exit := runDoctorProcess(t, tc.kind, "doctor --json")
			if exit != tc.exit {
				t.Errorf("exit = %d, want %d (stderr %q)", exit, tc.exit, stderr)
			}
			if strings.Contains(stdout, "\x1b") {
				t.Errorf("stdout contains ANSI escapes: %q", stdout)
			}
			var got struct {
				SchemaVersion int `json:"schema_version"`
				doctor.Report
			}
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("stdout is not a single JSON document: %v\n%s", err, stdout)
			}
			if got.SchemaVersion != doctor.JSONSchemaVersion || got.Failures != tc.failures || len(got.Checks) != 1 {
				t.Errorf("unexpected report: %+v", got)
			}
			if tc.exit != 0 && !strings.Contains(stderr, "1 check(s) failed") {
				t.Errorf("stderr = %q, want the failure summary", stderr)
			}
		})
	}
}

func TestDoctorJSON_RejectsFixAndBench(t *testing.T) {
	for _, flag := range []string{"--fix", "--bench"} {
		t.Run(flag, func(t *testing.T) {
			stdout, stderr, exit := runDoctorProcess(t, "healthy", "doctor --json "+flag)
			if exit != 1 || stdout != "" {
				t.Errorf("exit = %d, stdout = %q; want 1 and no output", exit, stdout)
			}
			if !strings.Contains(stderr, "[json "+strings.TrimPrefix(flag, "--")+"]") {
				t.Errorf("stderr does not name the conflicting flags: %q", stderr)
			}
		})
	}
}
