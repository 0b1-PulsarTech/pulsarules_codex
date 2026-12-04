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
				{
					Name:     "run",
					Kind:     syntax.NameFunction,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{Name: "a", Kind: syntax.NameParameter, Line: 1, Judged: true, Sibling: true},
				{Name: "b", Kind: syntax.NameParameter, Line: 1, Judged: true, Sibling: true},
			},
		},
		{
			name:  "private method with self",
			lines: []string{"class Box:", "    def _fill(self, item):", "        pass"},
			want: []syntax.Name{
				{
					Name:     "Box",
					Kind:     syntax.NameType,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{Name: "_fill", Kind: syntax.NameMethod, Line: 2, Judged: true, Sibling: true},
				{Name: "self", Kind: syntax.NameReceiver, Line: 2, Exempt: true, Sibling: true},
				{Name: "item", Kind: syntax.NameParameter, Line: 2, Judged: true, Sibling: true},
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
