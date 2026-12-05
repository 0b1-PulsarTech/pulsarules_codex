package toolref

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
		wantTerms    []string
		wantExempt   int
		wantProblems int
	}{
		{"defaults", nil, nil, 0, 0},
		{
			"configured",
			pass.ParamSet{ParamTerms: "acme, widget", ParamExempt: []string{"docs/**"}},
			[]string{"acme", "widget"},
			1, 0,
		},
		{"bad glob", pass.ParamSet{ParamExempt: []string{"["}}, nil, 0, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.terms, testCase.wantTerms) ||
				len(got.exempt) != testCase.wantExempt ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamTerms, ParamExempt}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
