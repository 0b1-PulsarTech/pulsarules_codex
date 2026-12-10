package run

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRunner_LeakStepRequiresANonzeroScan(t *testing.T) {
	t.Parallel()

	note := func(text string) string { return result("history-leak", "note", text) }
	testCases := []struct {
		name     string
		required string
		output   string
		want     report.Status
		summary  string
	}{
		{
			"counted scan passes", "true",
			sarif(note("scanned 12 added lines and 3 commit messages")),
			report.Pass, "scanned 12 added lines, 3 commit messages",
		},
		{
			"zero lines over commits fails", "true",
			sarif(note("scanned 0 added lines and 3 commit messages")),
			report.Fail, "scanned 0 added lines over 3 commits",
		},
		{
			"empty range is fine", "true",
			sarif(note("scanned 0 added lines and 0 commit messages")),
			report.Pass, "scanned 0 added lines, 0 commit messages",
		},
		{"no count fails when required", "true", sarif(), report.Fail, noTermsSummary},
		{"no count passes when optional", "false", sarif(), report.Pass, noTermsSummary},
		{
			"a leak finding fails", "false",
			sarif(
				result("history-leak", "error", "line names a home path"),
				result("other", "error", "unrelated"),
			),
			report.Fail, "1 leak findings",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{result: process.Result{Stdout: testCase.output}}
			step := builtinStep("leak", gate.KindLeak, map[string]string{
				"analyzer": "history-leak", "range": "main..HEAD",
				"require_scanned": testCase.required,
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
			if got.Status != testCase.want || got.Summary != testCase.summary {
				t.Errorf("step = %+v, want %s %q", got, testCase.want, testCase.summary)
			}
		})
	}
}

func TestRunner_NotesNeverCountAsFindings(t *testing.T) {
	t.Parallel()

	output := sarif(result("history-leak", "note", "scanned 5 added lines and 1 commit messages"))
	fake := &fakeExec{result: process.Result{Stdout: output}}
	step := builtinStep("history", gate.KindHistory, map[string]string{
		"scope": "history", "range": "main..HEAD",
	})
	got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
	if got.Status != report.Pass {
		t.Errorf("step = %+v, want the scan note ignored by the tally", got)
	}
}

func twoRunSarif(rule, level, text string) string {
	return `{"version":"2.1.0","runs":[` +
		`{"tool":{"driver":{"name":"pulsarules"}},"results":[` + result(rule, level, text) + `]},` +
		`{"tool":{"driver":{"name":"gitleaks"}},"results":[]}]}`
}

func TestRunner_LeakStepSurvivesASecondSarifRun(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		output  string
		want    report.Status
		summary string
	}{
		{
			"scan note is found",
			twoRunSarif("history-leak", "note", "scanned 0 added lines and 3 commit messages"),
			report.Fail,
			"scanned 0 added lines over 3 commits",
		},
		{
			"leak finding is found", twoRunSarif("history-leak", "error", "line names a home path"),
			report.Fail, "1 leak findings",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{result: process.Result{Stdout: testCase.output}}
			step := builtinStep("leak", gate.KindLeak, map[string]string{
				"analyzer": "history-leak", "range": "main..HEAD", "require_scanned": "true",
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
			if got.Status != testCase.want || got.Summary != testCase.summary {
				t.Errorf("step = %+v, want %s %q", got, testCase.want, testCase.summary)
			}
		})
	}
}

func TestRunner_LeakStepReusesTheHistoryRun(t *testing.T) {
	t.Parallel()

	output := sarif(result("history-leak", "note", "scanned 12 added lines and 3 commit messages"))
	fake := &fakeExec{result: process.Result{Stdout: output}}
	history := builtinStep("history", gate.KindHistory, map[string]string{
		"scope": "history", "range": "main..HEAD",
	})
	leak := builtinStep("leak", gate.KindLeak, map[string]string{
		"analyzer": "history-leak", "range": "main..HEAD", "require_scanned": "true",
	})
	runner := New(Options{
		Project: t.TempDir(), Binary: "/bin/pulsarules",
		Settings: gatecfg.Settings{FailOn: "info"}, Exec: fake.exec,
	})
	got := runner.Run(t.Context(), gate.Plan{history, leak})
	want := "scanned 12 added lines, 3 commit messages"
	if len(fake.calls) != 1 || got.Steps[1].Status != report.Pass || got.Steps[1].Summary != want {
		t.Errorf(
			"calls = %d leak = %+v, want one governance run and %q",
			len(fake.calls),
			got.Steps[1],
			want,
		)
	}
}
