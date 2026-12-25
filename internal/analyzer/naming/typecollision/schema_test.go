package typecollision

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/rolesuffix"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantMin      int
		wantSuffixes int
		wantProblems int
	}{
		{"defaults", nil, 3, len(rolesuffix.Default()), 0},
		{"off", pass.ParamSet{paramMinPackages: 0}, 0, len(rolesuffix.Default()), 0},
		{"two", pass.ParamSet{paramMinPackages: 2, paramSuffixes: "Dto"}, 2, 1, 0},
		{"one is refused", pass.ParamSet{paramMinPackages: 1}, 1, len(rolesuffix.Default()), 1},
		{"negative", pass.ParamSet{paramMinPackages: -2}, 3, len(rolesuffix.Default()), 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.minPackages != testCase.wantMin || len(got.suffixes) != testCase.wantSuffixes ||
				len(problems) != testCase.wantProblems || len(got.allow) != 0 {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramAllow, paramMinPackages, paramSuffixes}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
