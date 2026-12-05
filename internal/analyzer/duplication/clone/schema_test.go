package clone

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
		wantPackages int
		wantStmts    int
		wantProblems []string
	}{
		{"defaults", nil, 3, 4, nil},
		{"off", pass.ParamSet{paramMinPackages: 0}, 0, 4, nil},
		{"configured", pass.ParamSet{paramMinPackages: 2, paramMinStatement: 9}, 2, 9, nil},
		{
			"one package",
			pass.ParamSet{paramMinPackages: 1},
			1, 4,
			[]string{"min_packages: must be 0 or at least 2"},
		},
		{
			"negative statements",
			pass.ParamSet{paramMinStatement: -1},
			3, 4,
			[]string{"min_statements: want a whole number above 0"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.minPackages != testCase.wantPackages ||
				got.minStatements != testCase.wantStmts ||
				!slices.Equal(problems, testCase.wantProblems) ||
				len(got.allowed) != 0 {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramMinPackages, paramMinStatement, paramAllow}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
