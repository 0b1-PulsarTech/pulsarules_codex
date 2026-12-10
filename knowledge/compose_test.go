package knowledge

import (
	"maps"
	"slices"
	"testing"
)

func TestSkillSplitClauseRefs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		rules       []string
		wantRules   []string
		wantClauses map[string][]string
		wantErr     bool
	}{
		{name: "bare ids", rules: []string{"a", "b"}, wantRules: []string{"a", "b"}},
		{
			name: "one clause", rules: []string{"a#x"}, wantRules: []string{"a"},
			wantClauses: map[string][]string{"a": {"x"}},
		},
		{
			name: "comma list", rules: []string{"a#x,y", "b"}, wantRules: []string{"a", "b"},
			wantClauses: map[string][]string{"a": {"x", "y"}},
		},
		{
			name: "repeated rule merges", rules: []string{"a#x", "a#y"}, wantRules: []string{"a"},
			wantClauses: map[string][]string{"a": {"x", "y"}},
		},
		{name: "whole and subset", rules: []string{"a", "a#x"}, wantErr: true},
		{name: "subset and whole", rules: []string{"a#x", "a"}, wantErr: true},
		{name: "repeated clause", rules: []string{"a#x,x"}, wantErr: true},
		{name: "empty clause", rules: []string{"a#"}, wantErr: true},
		{name: "empty rule", rules: []string{"#x"}, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skill := Skill{ComposeRules: testCase.rules}
			err := skill.splitClauseRefs()
			if (err != nil) != testCase.wantErr {
				t.Fatalf("splitClauseRefs error = %v, wantErr %v", err, testCase.wantErr)
			}
			if testCase.wantErr {
				return
			}
			if !slices.Equal(skill.ComposeRules, testCase.wantRules) {
				t.Errorf("ComposeRules = %v, want %v", skill.ComposeRules, testCase.wantRules)
			}
			if !maps.EqualFunc(skill.ComposeClauses, testCase.wantClauses, slices.Equal) {
				t.Errorf("ComposeClauses = %v, want %v", skill.ComposeClauses, testCase.wantClauses)
			}
		})
	}
}
