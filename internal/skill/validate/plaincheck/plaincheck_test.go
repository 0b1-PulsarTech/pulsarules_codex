package plaincheck

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

func TestPlain(t *testing.T) {
	t.Parallel()

	member := family.Family{
		Members: []family.Member{
			{ID: "migrated-rule", Target: "rules/x.md"},
			{ID: "migrated-pattern", Target: "patterns/x.md"},
		},
	}
	testCases := []struct {
		name string
		idx  *knowledge.Index
		want []string
	}{
		{name: "empty index", idx: &knowledge.Index{}},
		{
			name: "only family members",
			idx: &knowledge.Index{
				Rules:    []knowledge.Rule{{ID: "migrated-rule"}},
				Patterns: []knowledge.Pattern{{ID: "migrated-pattern"}},
				Families: []family.Family{member},
			},
		},
		{
			name: "a pattern id does not migrate a rule of the same id",
			idx: &knowledge.Index{
				Rules:    []knowledge.Rule{{ID: "migrated-pattern"}},
				Families: []family.Family{member},
			},
			want: []string{"1 rules still in the plain format, not a family: migrated-pattern"},
		},
		{
			name: "plain rules and patterns",
			idx: &knowledge.Index{
				Rules:    []knowledge.Rule{{ID: "zeta"}, {ID: "migrated-rule"}, {ID: "alpha"}},
				Patterns: []knowledge.Pattern{{ID: "beta"}},
				Families: []family.Family{member},
			},
			want: []string{
				"2 rules still in the plain format, not a family: alpha, zeta",
				"1 patterns still in the plain format, not a family: beta",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Plain(testCase.idx); !slices.Equal(got, testCase.want) {
				t.Errorf("Plain = %q, want %q", got, testCase.want)
			}
		})
	}
}
