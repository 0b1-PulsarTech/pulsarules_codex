package validate

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestPrintProblems_StaysOnOneLine(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	printProblems(&out, []string{"skill a\n[ERROR] forged", "plain"})
	want := "validation failed:\n  - skill a\\n[ERROR] forged\n  - plain\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestSummaryLine(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		idx  *knowledge.Index
		want string
	}{
		{
			"empty",
			&knowledge.Index{},
			"ok: 0 rules, 0 patterns, 0 workflows, 0 skills, 0 subagents",
		},
		{
			"counts every kind",
			&knowledge.Index{
				Rules:     make([]knowledge.Rule, 2),
				Patterns:  make([]knowledge.Pattern, 3),
				Workflows: make([]knowledge.Workflow, 4),
				Skills:    make([]knowledge.Skill, 5),
				Subagents: make([]knowledge.Subagent, 1),
			},
			"ok: 2 rules, 3 patterns, 4 workflows, 5 skills, 1 subagents",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := summaryLine(testCase.idx); got != testCase.want {
				t.Errorf("summaryLine = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestPrintWarnings_StaysOnOneLine(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	printWarnings(&out, []string{"skill a\n[ERROR] forged", "plain"})
	want := "warnings:\n  - skill a\\n[ERROR] forged\n  - plain\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestPrintWarnings_NoneIsSilent(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	printWarnings(&out, nil)
	if out.Len() != 0 {
		t.Errorf("output = %q, want empty", out.String())
	}
}
