//go:build unix

package run

import (
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

func realRunner(t *testing.T, reruns int) *Runner {
	t.Helper()
	return New(Options{
		Project: t.TempDir(), LogDir: t.TempDir(), TmpDir: t.TempDir(),
		Settings: gatecfg.Settings{FlakeReruns: reruns},
	})
}

func TestRunner_RealProcessFlakyThenPass(t *testing.T) {
	t.Parallel()

	script := "if [ -f seen ]; then echo second; exit 0; else touch seen; echo first; exit 1; fi"
	got := realRunner(t, 1).Run(t.Context(), gate.Plan{extStep("flaky", "sh", "-c", script)})
	step := got.Steps[0]
	if step.Status != report.Flaky || step.Reruns != 1 || step.Log == "" {
		t.Errorf("step = %+v, want flaky after one rerun with a log", step)
	}
}

func TestRunner_RealProcessTimeoutKillsTheTree(t *testing.T) {
	t.Parallel()

	step := extStep("slow", "sh", "-c", "sleep 30 & wait")
	step.Timeout = 300 * time.Millisecond
	started := time.Now()
	got := realRunner(t, 1).Run(t.Context(), gate.Plan{step})
	if got.Steps[0].Status != report.Fail || got.Steps[0].Summary != "timed out after 300ms" {
		t.Errorf("step = %+v, want a timeout failure", got.Steps[0])
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Errorf("step took %v, the timeout did not stop the tree", elapsed)
	}
}

func TestRunner_RealProcessFailureTail(t *testing.T) {
	t.Parallel()

	runner := realRunner(t, 0)
	plan := gate.Plan{extStep("bad", "sh", "-c", "echo boom; exit 3")}
	step := runner.Run(t.Context(), plan).Steps[0]
	got := report.Step{Status: step.Status, Exit: step.Exit, Summary: step.Summary}
	want := report.Step{Status: report.Fail, Exit: 3, Summary: "boom"}
	if got != want {
		t.Errorf("step = %+v, want %+v", got, want)
	}
}
