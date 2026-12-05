package commitorder

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		raw            pass.ParamSet
		wantRange      string
		wantAutomation int
		wantProblems   int
	}{
		{"defaults", nil, "", len(defaultAutomation()), 0},
		{
			"range",
			pass.ParamSet{ParamRange: "main..HEAD"},
			"main..HEAD",
			len(defaultAutomation()),
			0,
		},
		{"automation replaces", pass.ParamSet{ParamAutomation: []string{"ci/**"}}, "", 1, 0},
		{"bad glob", pass.ParamSet{ParamAutomation: []string{"["}}, "", 0, 1},
		{"wrong range type", pass.ParamSet{ParamRange: 3}, "", len(defaultAutomation()), 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.rng != testCase.wantRange || len(got.automation) != testCase.wantAutomation ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != "commit-order" || got.Rule != "commits" ||
		!slices.Equal(got.ParamNames(), []string{"automation", "range"}) {
		t.Fatalf("Describe() = %+v", got)
	}
	if got.Schema == nil || got.Summary == "" || got.Severity == "" {
		t.Fatalf("Describe() = %+v", got)
	}
}
