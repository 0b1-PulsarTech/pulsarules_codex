package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_VariableNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Name
	}{
		{
			name:  "variables constants and loop variables",
			lines: []string{"LIMIT = 5", "count = 1", "for idx in range(3):", "    _ = idx"},
			want: []syntax.Name{
				{
					Name:     "LIMIT",
					Kind:     syntax.NameConstant,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{
					Name:     "count",
					Kind:     syntax.NameVariable,
					Line:     2,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{
					Name:     "idx",
					Kind:     syntax.NameLoopVariable,
					Line:     3,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{
					Name:    "_",
					Kind:    syntax.NameVariable,
					Line:    4,
					Exempt:  true,
					Judged:  true,
					Sibling: true,
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Names
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("names %+v, want %+v", got, testCase.want)
			}
		})
	}
}
