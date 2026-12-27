package run

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRunner_ReminderDecidesNothing(t *testing.T) {
	t.Parallel()

	reminder := func(level string) string {
		return `{"ruleId":"stale-doc","level":"` + level +
			`","message":{"text":"look"},"properties":{"reminder":true}}`
	}
	testCases := []struct {
		name   string
		output string
		want   report.Step
	}{
		{
			"alone it passes and is shown", sarif(reminder("warning")),
			report.Step{
				Status: report.Pass, Summary: "nothing to fix, 1 to look at",
				Reminders: "stale_doc [reminder] look",
			},
		},
		{
			"beside a finding it is not counted",
			sarif(reminder("warning"), result("b", "warning", "w")),
			report.Step{
				Status: report.Fail, Summary: "1 findings at or above info",
				Tail: "b [warning] w", Reminders: "stale_doc [reminder] look",
			},
		},
		{
			"raised to error it fails", sarif(reminder("error")),
			report.Step{
				Status: report.Fail, Summary: "1 findings at or above info",
				Tail: "stale_doc [error] look",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{result: process.Result{Stdout: testCase.output}}
			step := builtinStep("governance", gate.KindGovernance, map[string]string{
				"scope": "changed",
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: "info"}, step)
			want := testCase.want
			want.ID, want.Kind, want.Source, want.Dir = got.ID, got.Kind, got.Source, got.Dir
			want.Duration, want.Log = got.Duration, got.Log
			if got != want {
				t.Errorf("step = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRunner_RemindersPassAtAnyFailOn(t *testing.T) {
	t.Parallel()

	results := make([]string, 0, 11)
	for index := range 11 {
		results = append(results, fmt.Sprintf(
			`{"ruleId":"loose-dict","level":"note","message":{"text":"look %d"},`+
				`"properties":{"reminder":true}}`,
			index,
		))
	}
	output := sarif(results...)
	for _, failOn := range []string{"info", "warning", "error"} {
		t.Run(failOn, func(t *testing.T) {
			t.Parallel()

			fake := &fakeExec{result: process.Result{Stdout: output}}
			step := builtinStep("governance", gate.KindGovernance, map[string]string{
				"scope": "full",
			})
			got := runBuiltinStep(t, fake, gatecfg.Settings{FailOn: failOn}, step)
			if got.Status != report.Pass || got.Summary != "nothing to fix, 11 to look at" {
				t.Fatalf("step = %+v, want pass with 11 reminders", got)
			}
			if !strings.Contains(got.Reminders, "... and 8 more in the step log") {
				t.Fatalf("Reminders = %q, want the cut line", got.Reminders)
			}
			if !strings.Contains(got.Reminders, "loose_dict [reminder] look 0") {
				t.Fatalf("Reminders = %q, want the first reminder line", got.Reminders)
			}
		})
	}
}
