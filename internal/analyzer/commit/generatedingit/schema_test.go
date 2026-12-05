package generatedingit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		raw           pass.ParamSet
		wantInGit     bool
		wantAllow     int
		wantGenerated int
		wantProblems  int
	}{
		{"defaults", nil, true, 0, 0, 0},
		{"ci policy", pass.ParamSet{ParamGeneratedInGit: false}, false, 0, 0, 0},
		{
			"lists",
			pass.ParamSet{ParamAllow: []string{"a/**"}, ParamGenerated: []string{"b/**"}},
			true,
			1,
			1,
			0,
		},
		{"bad glob", pass.ParamSet{ParamAllow: []string{"["}}, true, 0, 0, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.isInGit != testCase.wantInGit || len(got.allow) != testCase.wantAllow ||
				len(
					got.generated,
				) != testCase.wantGenerated || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{ParamGeneratedInGit, ParamAllow, ParamGenerated}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
