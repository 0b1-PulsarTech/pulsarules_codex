package controlflow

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
		want         settings
		wantProblems int
	}{
		{name: "defaults", want: settings{minIfComplexity: 4}},
		{
			name: "forbidden else and a tighter limit",
			raw:  pass.ParamSet{paramForbidElse: true, paramMinIfComplexity: 3},
			want: settings{isElseForbidden: true, minIfComplexity: 3},
		},
		{
			name:         "wrong types",
			raw:          pass.ParamSet{paramForbidElse: "maybe", paramMinIfComplexity: "low"},
			want:         settings{minIfComplexity: 4},
			wantProblems: 2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got != testCase.want || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(
		got,
		[]string{paramForbidElse, paramMinIfComplexity},
	) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
