package ordertiebreak

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantID       bool
		wantSeq      bool
		wantProblems int
	}{
		{"defaults", nil, true, false, 0},
		{"configured", pass.ParamSet{paramUnique: []any{"seq"}}, false, true, 0},
		{"wrong type", pass.ParamSet{paramUnique: 4}, false, false, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.unique.Match("id") != testCase.wantID ||
				got.unique.Match("seq") != testCase.wantSeq ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramPaths, paramUnique, paramTimeCol, paramBatch}
	if desc.ID != ID || desc.Rule != "database" || !slices.Equal(desc.ParamNames(), want) {
		t.Fatalf("descriptor = %+v", desc)
	}
}
