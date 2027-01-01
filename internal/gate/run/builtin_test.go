package run

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type fakeExec struct {
	calls  []process.Command
	result process.Result
	err    error
}

func (fake *fakeExec) exec(_ context.Context, cmd process.Command) (process.Result, error) {
	fake.calls = append(fake.calls, cmd)
	return fake.result, fake.err
}

func sarif(results ...string) string {
	return `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"pulsarules","rules":[]}},` +
		`"results":[` + strings.Join(results, ",") + `]}]}`
}

func result(rule, level, text string) string {
	return fmt.Sprintf(
		`{"ruleId":%q,"level":%q,"message":{"text":%q}}`, rule, level, text,
	)
}

func builtinStep(id string, kind gate.Kind, options map[string]string) gate.Step {
	return gate.Step{
		ID: id, Kind: kind, Source: gate.SourceBuiltin, Dir: ".", Status: gate.StatusReady,
		Timeout: time.Minute, Options: options,
	}
}

func runBuiltinStep(
	t *testing.T, fake *fakeExec, settings gatecfg.Settings, step gate.Step,
) report.Step {
	t.Helper()
	runner := New(Options{
		Project: t.TempDir(), LogDir: t.TempDir(), Binary: "/bin/pulsarules",
		Settings: settings, Exec: fake.exec,
	})
	return runner.Run(t.Context(), gate.Plan{step}).Steps[0]
}

func errExitOne() error {
	return &process.Error{Name: "pulsarules", Err: errors.New("exit status 1")}
}

type exitStatus int

func (status exitStatus) Error() string { return fmt.Sprintf("exit status %d", int(status)) }

func (status exitStatus) ExitCode() int { return int(status) }

func TestRunner_UncheckedPartIsNotJudged(t *testing.T) {
	t.Parallel()

	const (
		gap     = "governance: not checked: the lint of packages (.golangci.yml changed)"
		summary = "not judged: governance did not check part of the change"
		hinted  = summary + "; run the gate with --scope full"
		unread  = "governance: not checked: 1 dart files could not be read: boom"
		mend    = summary + "; fix the reason below and run again"
	)
	testCases := []struct {
		name   string
		scope  string
		gaps   string
		output string
		exit   exitStatus
		want   report.Step
	}{
		{
			"a file that was not read asks for its reason to be fixed", "changed", unread, sarif(),
			2,
			report.Step{Status: report.Unavailable, Summary: mend, Tail: unread},
		},
		{
			"a changed run suggests the full scope", "changed", gap, sarif(), 2,
			report.Step{Status: report.Unavailable, Summary: hinted, Tail: gap},
		},
		{
			"a full run has no wider scope to suggest", "full", gap, sarif(), 2,
			report.Step{Status: report.Unavailable, Summary: summary, Tail: gap},
		},
		{
			"findings outrank the gap", "changed", gap, sarif(result("a", "error", "e")), 1,
			report.Step{Status: report.Fail, Summary: "1 findings at or above info"},
		},
		{
			"a failed run stays a failure", "changed", gap, sarif(), 1,
			report.Step{Status: report.Fail, Summary: "governance exited with an error"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{
				result: process.Result{Stdout: testCase.output, Stderr: testCase.gaps + "\n"},
				err:    &process.Error{Name: "pulsarules", Err: testCase.exit},
			}
			step := builtinStep("governance", gate.KindGovernance, map[string]string{
				"scope": testCase.scope,
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
			if got.Status != testCase.want.Status || got.Summary != testCase.want.Summary {
				t.Errorf("step = %+v, want %+v", got, testCase.want)
			}
			if testCase.want.Tail != "" && got.Tail != testCase.want.Tail {
				t.Errorf("tail = %q, want %q", got.Tail, testCase.want.Tail)
			}
		})
	}
}

func TestRunner_GovernanceTallyHonorsFailOn(t *testing.T) {
	t.Parallel()

	output := sarif(
		result("a", "note", "n"),
		result("b", "warning", "w"),
		result("c", "error", "e"),
	)
	testCases := []struct {
		name   string
		failOn string
		want   string
	}{
		{"info counts every finding", "info", "3 findings at or above info"},
		{"warning skips notes", "warning", "2 findings at or above warning"},
		{"error counts errors only", "error", "1 findings at or above error"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{result: process.Result{Stdout: output}, err: errExitOne()}
			step := builtinStep("governance", gate.KindGovernance, map[string]string{
				"scope": "full", "all_files": "true",
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: testCase.failOn}, step)
			if got.Status != report.Fail || got.Summary != testCase.want {
				t.Errorf("step = %+v, want fail %q", got, testCase.want)
			}
		})
	}
}

func TestRunner_GovernanceCleanRunPasses(t *testing.T) {
	t.Parallel()

	fake := &fakeExec{result: process.Result{Stdout: sarif()}}
	step := builtinStep("governance", gate.KindGovernance, map[string]string{
		"scope": "full", "all_files": "true",
	})
	got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info", RequireTools: true}, step)
	if got.Status != report.Pass || got.Summary != "no findings" {
		t.Errorf("step = %+v, want pass with no findings", got)
	}
	want := []string{
		"governance", "--project", fake.calls[0].Dir, "--scope", "full", "--all-files",
		"--format", "sarif", "--require-tools",
	}
	if fake.calls[0].Name != "/bin/pulsarules" || !slices.Equal(fake.calls[0].Args, want) {
		t.Errorf("command = %s %v, want args %v", fake.calls[0].Name, fake.calls[0].Args, want)
	}
}

func TestRunner_HistoryPassesTheRange(t *testing.T) {
	t.Parallel()

	fake := &fakeExec{result: process.Result{Stdout: sarif()}}
	step := builtinStep("history", gate.KindHistory, map[string]string{
		"scope": "history", "range": "main..HEAD",
	})
	runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
	args := fake.calls[0].Args
	if !slices.Contains(args, "main..HEAD") || !slices.Contains(args, "history") {
		t.Errorf("args = %v, want scope history and the range", args)
	}
}

func TestRunner_MissingToolsAreUnavailableNotFailed(t *testing.T) {
	t.Parallel()

	notRun := "1 analyzer did not run: golangci-lint (not installed)"
	testCases := []struct {
		name   string
		output string
		want   report.Status
	}{
		{"no findings", sarif(), report.Unavailable},
		{"findings outrank", sarif(result("a", "error", "e")), report.Fail},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{
				result: process.Result{Stdout: testCase.output, Stderr: notRun}, err: errExitOne(),
			}
			step := builtinStep(
				"governance",
				gate.KindGovernance,
				map[string]string{"scope": "full"},
			)
			got := runBuiltinStep(
				t,
				fake,
				gatecfg.Settings{FailOn: "info", RequireTools: true},
				step,
			)
			if got.Status != testCase.want {
				t.Errorf("status = %s, want %s (%+v)", got.Status, testCase.want, got)
			}
		})
	}
}

func TestRunner_UnreadableSarifFails(t *testing.T) {
	t.Parallel()

	fake := &fakeExec{result: process.Result{Stdout: "oops", Stderr: "panic: x"}, err: errExitOne()}
	step := builtinStep("governance", gate.KindGovernance, map[string]string{"scope": "full"})
	got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
	if got.Status != report.Fail || !strings.Contains(got.Tail, "panic: x") {
		t.Errorf("step = %+v, want fail with the stderr tail", got)
	}
}

func TestRunner_ValidateFollowsTheExitCode(t *testing.T) {
	t.Parallel()

	fake := &fakeExec{result: process.Result{Stdout: "ok: 3 rules\n"}}
	step := builtinStep("validate", gate.KindValidate, map[string]string{"overlay": "true"})
	got := runBuiltinStep(t, fake, gatecfg.Settings{}, step)
	if got.Status != report.Pass || got.Summary != "ok: 3 rules" ||
		fake.calls[0].Args[0] != "validate" {
		t.Errorf("step = %+v args %v, want pass running validate", got, fake.calls[0].Args)
	}
	failing := &fakeExec{result: process.Result{Stderr: "bad rule"}, err: errExitOne()}
	if got = runBuiltinStep(t, failing, gatecfg.Settings{}, step); got.Status != report.Fail {
		t.Errorf("status = %s, want fail", got.Status)
	}
}

func TestRunner_Argv(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		step gate.Step
		want []string
	}{
		{
			name: "an external step runs its own command",
			step: gate.Step{Source: gate.SourceConfig, Run: []string{"go", "vet"}},
			want: []string{"go", "vet"},
		},
		{
			name: "a built-in step runs this binary",
			step: gate.Step{
				Source: gate.SourceBuiltin, Kind: gate.KindHistory,
				Options: map[string]string{"scope": "history", "range": "main..HEAD"},
			},
			want: []string{
				"pulsarules_cli", "governance", "--project", "/repo", "--scope", "history",
				"--range", "main..HEAD", "--format", "sarif",
			},
		},
		{
			name: "a changed governance names its base",
			step: gate.Step{
				Source: gate.SourceBuiltin, Kind: gate.KindGovernance,
				Options: map[string]string{
					"scope": "changed", "base": "main", "new_findings": "true",
				},
			},
			want: []string{
				"pulsarules_cli", "governance", "--project", "/repo", "--scope", "changed",
				"--base", "main", "--new-findings", "--format", "sarif",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runner := New(Options{Binary: "pulsarules_cli", Project: "/repo"})
			if got := runner.Argv(testCase.step); !slices.Equal(got, testCase.want) {
				t.Errorf("Argv = %q, want %q", got, testCase.want)
			}
		})
	}
}
