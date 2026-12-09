package knowledge

import (
	"slices"
	"testing"
)

func TestIndex_SkillsForRule(t *testing.T) {
	t.Parallel()

	idx, err := NewIndex([]Skill{
		{ID: "go-style", Order: 10, Languages: []string{"go"}, ComposeRules: []string{"naming"}},
		{
			ID:           "dart-style",
			Order:        20,
			Languages:    []string{"dart"},
			ComposeRules: []string{"naming"},
		},
		{ID: "neutral", Order: 5, ComposeRules: []string{"naming", "security"}},
		{ID: "late", Order: 90, ComposeRules: []string{"naming"}},
	})
	if err != nil {
		t.Fatalf("new index: %v", err)
	}

	testCases := []struct {
		name string
		rule string
		lang string
		want []string
	}{
		{
			name: "go file keeps neutral and go skills in order",
			rule: "naming",
			lang: "go",
			want: []string{"neutral", "go-style", "late"},
		},
		{
			name: "dart file drops the go skill",
			rule: "naming",
			lang: "dart",
			want: []string{"neutral", "dart-style", "late"},
		},
		{
			name: "unknown language keeps only neutral skills",
			rule: "naming",
			lang: "",
			want: []string{"neutral", "late"},
		},
		{name: "rule with one skill", rule: "security", lang: "go", want: []string{"neutral"}},
		{name: "rule no skill composes", rule: "nothing", lang: "go", want: nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := idx.SkillsForRule(
				testCase.rule,
				testCase.lang,
				func(string) bool { return true },
			)
			if !slices.Equal(got, testCase.want) {
				t.Errorf(
					"SkillsForRule(%q, %q) = %v, want %v",
					testCase.rule,
					testCase.lang,
					got,
					testCase.want,
				)
			}
		})
	}
}
