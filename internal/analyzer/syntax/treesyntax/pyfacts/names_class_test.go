package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_ClassNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Name
	}{
		{
			name: "class attributes are fields unless screaming, and types derive names",
			lines: []string{
				"class Box:",
				"    size = 1",
				"    LIMIT = 2",
				"    def grow(self, user: User, n=0):",
				"        box: Box = mod.Box()",
				"        other = make()",
			},
			want: []syntax.Name{
				{
					Name:     "Box",
					Kind:     syntax.NameType,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{Name: "size", Kind: syntax.NameVariable, Line: 2, Exported: true},
				{
					Name:     "LIMIT",
					Kind:     syntax.NameConstant,
					Line:     3,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{
					Name: "grow", Kind: syntax.NameMethod, Line: 4, Exported: true, Judged: true,
					Sibling: true,
				},
				{Name: "self", Kind: syntax.NameReceiver, Line: 4, Exempt: true, Sibling: true},
				{
					Name: "user", Kind: syntax.NameParameter, Line: 4, Judged: true, Sibling: true,
					TypeDerived: true,
				},
				{Name: "n", Kind: syntax.NameParameter, Line: 4, Judged: true, Sibling: true},
				{
					Name: "box", Kind: syntax.NameVariable, Line: 5, Judged: true, Sibling: true,
					TypeDerived: true,
				},
				{Name: "other", Kind: syntax.NameVariable, Line: 6, Judged: true, Sibling: true},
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
