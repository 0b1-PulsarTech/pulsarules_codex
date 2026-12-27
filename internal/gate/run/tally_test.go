package run

import (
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
				Reminders: "stale_doc [warning] look",
			},
		},
		{
			"beside a finding it is not counted",
			sarif(reminder("warning"), result("b", "warning", "w")),
			report.Step{
				Status: report.Fail, Summary: "1 findings at or above info",
				Tail: "b [warning] w", Reminders: "stale_doc [warning] look",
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
