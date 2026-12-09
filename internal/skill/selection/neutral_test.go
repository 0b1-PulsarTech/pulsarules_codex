package selection

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestChoiceResolve_NeutralOnly(t *testing.T) {
	t.Parallel()

	idx := &knowledge.Index{Skills: []knowledge.Skill{
		{ID: "project-router", Order: 0, AlwaysLoad: true},
		{ID: "go-style", Order: 10, AlwaysLoad: true, Languages: []string{"go"}},
		{ID: "commits", Order: 20},
		{ID: "dart-style", Order: 30, Languages: []string{"dart"}},
	}}
	testCases := []struct {
		name string
		sel  Choice
		want []string
	}{
		{
			name: "neutral only keeps language-free skills",
			sel:  Choice{All: true, NeutralOnly: true},
			want: []string{"project-router", "commits"},
		},
		{
			name: "unknown languages keep every skill",
			sel:  Choice{All: true},
			want: []string{"project-router", "go-style", "commits", "dart-style"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, _ := testCase.sel.Resolve(idx)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Resolve = %v, want %v", got, testCase.want)
			}
		})
	}
}
