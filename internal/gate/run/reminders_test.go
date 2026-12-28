package run

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
)

func TestReminderLines(t *testing.T) {
	t.Parallel()

	diag := func(rule string, index int) lintformat.Diagnostic {
		return lintformat.Diagnostic{
			Code: rule, File: "a.go", Line: index + 1,
			Message: fmt.Sprintf("finding %d", index),
		}
	}
	many := func(rule string, count int) []lintformat.Diagnostic {
		found := make([]lintformat.Diagnostic, 0, count)
		for index := range count {
			found = append(found, diag(rule, index))
		}
		return found
	}
	fourRules := append(
		many("alpha", 4),
		many("beta", 4)...,
	)
	fourRules = append(fourRules, many("gamma", 4)...)
	fourRules = append(fourRules, many("delta", 4)...)
	testCases := []struct {
		name  string
		diags []lintformat.Diagnostic
		want  string
	}{
		{name: "no reminders"},
		{
			name:  "three lines of one rule",
			diags: many("loose-dict", 3),
			want: strings.Join([]string{
				"loose-dict [reminder] a.go:1 finding 0",
				"loose-dict [reminder] a.go:2 finding 1",
				"loose-dict [reminder] a.go:3 finding 2",
			}, "\n"),
		},
		{
			name:  "eleven of one rule",
			diags: many("loose-dict", 11),
			want: strings.Join([]string{
				"loose-dict [reminder] a.go:1 finding 0",
				"loose-dict [reminder] a.go:2 finding 1",
				"loose-dict [reminder] a.go:3 finding 2",
				"... and 8 more in the step log",
			}, "\n"),
		},
		{
			name:  "four rules cap at ten lines",
			diags: fourRules,
			want: strings.Join([]string{
				"alpha [reminder] a.go:1 finding 0",
				"alpha [reminder] a.go:2 finding 1",
				"alpha [reminder] a.go:3 finding 2",
				"beta [reminder] a.go:1 finding 0",
				"beta [reminder] a.go:2 finding 1",
				"beta [reminder] a.go:3 finding 2",
				"delta [reminder] a.go:1 finding 0",
				"delta [reminder] a.go:2 finding 1",
				"delta [reminder] a.go:3 finding 2",
				"gamma [reminder] a.go:1 finding 0",
				"... and 6 more in the step log",
			}, "\n"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := reminderLines(testCase.diags); got != testCase.want {
				t.Fatalf("reminderLines() =\n%s\nwant:\n%s", got, testCase.want)
			}
		})
	}
}
