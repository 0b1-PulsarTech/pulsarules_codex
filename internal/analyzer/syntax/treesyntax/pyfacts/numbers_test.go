package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Numbers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Number
	}{
		{
			name:  "literal in a function",
			lines: []string{"def f(a):", "    return a * 42"},
			want:  []syntax.Number{{Value: "42", Func: "f", Line: 2}},
		},
		{
			name:  "floats hex and separators",
			lines: []string{"x = 0.5", "y = 0xFF", "z = 1_000"},
			want: []syntax.Number{
				{Value: "0.5", Line: 1}, {Value: "0xFF", Line: 2}, {Value: "1_000", Line: 3},
			},
		},
		{
			name:  "screaming constant is named",
			lines: []string{"LIMIT = 5", "class K:", "    MAX_SIZE = 10", "limit = 7"},
			want:  []syntax.Number{{Value: "7", Line: 4}},
		},
		{
			name:  "lambda right side of a constant is logic",
			lines: []string{"SCALE = lambda q: q * 42"},
			want:  []syntax.Number{{Value: "42", Func: "SCALE", Line: 1}},
		},
		{
			name:  "ternary right side of a constant is logic",
			lines: []string{"LIMIT = 3 if flag else 7"},
			want:  []syntax.Number{{Value: "3", Line: 1}, {Value: "7", Line: 1}},
		},
		{
			name:  "type annotation literal is skipped",
			lines: []string{"def f(a: Literal[3]) -> Literal[4]:", "    return 5"},
			want:  []syntax.Number{{Value: "5", Func: "f", Line: 2}},
		},
		{
			name:  "default value and nested function name",
			lines: []string{"def f(a=8):", "    g = lambda q: q + 9"},
			want: []syntax.Number{
				{Value: "8", Func: "f", Line: 1}, {Value: "9", Func: "g", Line: 2},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Numbers
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("numbers %+v, want %+v", got, testCase.want)
			}
		})
	}
}
