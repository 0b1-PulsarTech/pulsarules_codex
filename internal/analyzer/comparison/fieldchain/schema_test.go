package fieldchain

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
		wantMin      int
		wantProblems int
	}{
		{"defaults", nil, defaultMinFields, 0},
		{"configured", pass.ParamSet{paramMinFields: 4}, 4, 0},
		{"wrong type", pass.ParamSet{paramMinFields: "wide"}, defaultMinFields, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.minFields != testCase.wantMin || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{paramMinFields}) {
		t.Fatalf("params = %q", got)
	}
	if got := desc.PerPathNames(); !slices.Equal(got, []string{paramMinFields}) {
		t.Fatalf("per path = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
