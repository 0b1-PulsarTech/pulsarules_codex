package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Names(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Name
	}{
		{
			name:  "function and parameters",
			lines: []string{"def run(a, b=1):", "    pass"},
			want: []syntax.Name{
				{Name: "run", Kind: syntax.NameFunction, Line: 1, Exported: true},
				{Name: "a", Kind: syntax.NameParameter, Line: 1},
				{Name: "b", Kind: syntax.NameParameter, Line: 1},
			},
		},
		{
			name:  "private method with self",
			lines: []string{"class Box:", "    def _fill(self, item):", "        pass"},
			want: []syntax.Name{
				{Name: "Box", Kind: syntax.NameType, Line: 1, Exported: true},
				{Name: "_fill", Kind: syntax.NameMethod, Line: 2},
				{Name: "self", Kind: syntax.NameReceiver, Line: 2, Exempt: true},
				{Name: "item", Kind: syntax.NameParameter, Line: 2},
			},
		},
		{
			name:  "variables constants and loop variables",
			lines: []string{"LIMIT = 5", "count = 1", "for idx in range(3):", "    _ = idx"},
			want: []syntax.Name{
				{Name: "LIMIT", Kind: syntax.NameConstant, Line: 1, Exported: true},
				{Name: "count", Kind: syntax.NameVariable, Line: 2, Exported: true},
				{Name: "idx", Kind: syntax.NameLoopVariable, Line: 3, Exported: true},
				{Name: "_", Kind: syntax.NameVariable, Line: 4, Exempt: true},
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
