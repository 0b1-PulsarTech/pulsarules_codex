package run

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRunner_NonRunnableStepsNeverRun(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		status   gate.Status
		optional bool
		want     report.Status
	}{
		{"untrusted", gate.StatusUntrusted, false, report.Untrusted},
		{"unavailable", gate.StatusUnavailable, false, report.Unavailable},
		{"optional unavailable", gate.StatusUnavailable, true, report.Skip},
		{"unconfigured", gate.StatusUnconfigured, false, report.Skip},
		{"skipped", gate.StatusSkipped, false, report.Skip},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeStream{}
			step := extStep("go-test", "go", "test")
			step.Status, step.Optional, step.Reason = testCase.status, testCase.optional, "why"
			got := newRunner(t, fake, gatecfg.Settings{}).Run(t.Context(), gate.Plan{step})
			if len(fake.calls) != 0 {
				t.Fatalf("process started %d times for a %s step", len(fake.calls), testCase.name)
			}
			if got.Steps[0].Status != testCase.want || got.Steps[0].Summary != "why" {
				t.Errorf("step = %+v, want status %s summary why", got.Steps[0], testCase.want)
			}
		})
	}
}

func TestRunner_ExitCodes(t *testing.T) {
	t.Parallel()

	failure := errors.New("exit status 3")
	testCases := []struct {
		name     string
		result   scripted
		skip     []int
		want     report.Status
		wantExit int
	}{
		{"clean exit", scripted{out: "ok\n"}, nil, report.Pass, 0},
		{"failing exit", scripted{out: "boom\n", exit: 3, err: failure}, nil, report.Fail, 3},
		{"no tests exit", scripted{exit: 5, err: failure}, []int{5}, report.Skip, 5},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeStream{plan: []scripted{testCase.result}}
			step := extStep("pytest", "pytest")
			step.SkipExits = testCase.skip
			got := newRunner(t, fake, gatecfg.Settings{}).Run(t.Context(), gate.Plan{step})
			if got.Steps[0].Status != testCase.want || got.Steps[0].Exit != testCase.wantExit {
				t.Errorf(
					"step = %+v, want %s exit %d",
					got.Steps[0],
					testCase.want,
					testCase.wantExit,
				)
			}
		})
	}
}

func TestRunner_CommandCarriesLimits(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{}
	runner := newRunner(t, fake, gatecfg.Settings{MemoryMax: "8G"})
	step := extStep("go-build", "go", "vet", "./...")
	step.Dir, step.Timeout, step.Env = "sub", 2*time.Minute, []string{"A=1"}
	runner.Run(t.Context(), gate.Plan{step})

	cmd := fake.calls[0]
	if cmd.Name != "go" || !slices.Equal(cmd.Args, []string{"vet", "./..."}) {
		t.Errorf("command = %s %v", cmd.Name, cmd.Args)
	}
	if cmd.Timeout != 2*time.Minute || cmd.MemoryMax != 8<<30 || !cmd.AllowUncapped {
		t.Errorf("limits = %v %d %v", cmd.Timeout, cmd.MemoryMax, cmd.AllowUncapped)
	}
	if !slices.Contains(cmd.Env, "A=1") || !slices.ContainsFunc(cmd.Env, isTmpEnv) {
		t.Errorf("env = %v, want A=1 and a TMPDIR", cmd.Env)
	}
}

func isTmpEnv(pair string) bool { return len(pair) > 7 && pair[:7] == "TMPDIR=" }

func TestRunner_DurationUsesTheClock(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fake := &fakeStream{plan: []scripted{{sleep: 3 * time.Second}}}
		got := newRunner(t, fake, gatecfg.Settings{}).Run(
			context.Background(), gate.Plan{extStep("go-build", "go", "vet")},
		)
		if got.Steps[0].Duration != 3*time.Second {
			t.Errorf("Duration = %v, want 3s", got.Steps[0].Duration)
		}
	})
}

func TestRunner_TimeoutFailsWithoutRerun(t *testing.T) {
	t.Parallel()

	timeout := &process.Error{Name: "go", Err: context.DeadlineExceeded}
	fake := &fakeStream{plan: []scripted{{err: timeout, exit: -1}, {}}}
	got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 1}).Run(
		t.Context(), gate.Plan{extStep("go-test", "go", "test")},
	)
	if len(fake.calls) != 1 {
		t.Errorf("a timed out step started %d times, want 1", len(fake.calls))
	}
	if got.Steps[0].Status != report.Fail || got.Steps[0].Summary != "timed out after 1m0s" {
		t.Errorf("step = %+v", got.Steps[0])
	}
}

func TestRunner_MissingBinaryIsUnavailable(t *testing.T) {
	t.Parallel()

	missing := &process.Error{Name: "dart", Err: exec.ErrNotFound}
	fake := &fakeStream{plan: []scripted{{err: missing}}}
	got := newRunner(t, fake, gatecfg.Settings{}).Run(
		t.Context(), gate.Plan{extStep("dart-test", "dart", "test")},
	)
	if got.Steps[0].Status != report.Unavailable || got.ExitCode() != 2 {
		t.Errorf("step = %+v exit %d, want unavailable and exit 2", got.Steps[0], got.ExitCode())
	}
}
