package agentfiles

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
		wantExtra    bool
		wantAllow    bool
		wantProblems int
	}{
		{"defaults", nil, false, false, 0},
		{
			"configured",
			pass.ParamSet{ParamPaths: []any{"GEMINI.md"}, ParamAllow: []any{"testdata/**"}},
			true, true, 0,
		},
		{"wrong type", pass.ParamSet{ParamAllow: 4}, false, false, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.extra.Match("GEMINI.md") != testCase.wantExtra ||
				got.allow.Match("testdata/a.md") != testCase.wantAllow ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamPaths, ParamAllow}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
