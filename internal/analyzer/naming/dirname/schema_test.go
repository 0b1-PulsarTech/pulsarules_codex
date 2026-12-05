package dirname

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
		wantInclude  int
		wantPattern  string
		wantProblems int
	}{
		{"defaults", nil, 0, `^[a-z][a-z0-9]*$`, 0},
		{
			"configured",
			pass.ParamSet{paramInclude: []string{"lib/**"}, paramPattern: "^x$"},
			1, "^x$", 0,
		},
		{"wrong type", pass.ParamSet{paramPattern: 4}, 0, `^[a-z][a-z0-9]*$`, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if len(got.include) != testCase.wantInclude || got.pattern != testCase.wantPattern ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramInclude, paramExempt, paramPattern}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
