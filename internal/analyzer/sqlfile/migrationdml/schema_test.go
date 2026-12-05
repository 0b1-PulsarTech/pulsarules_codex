package migrationdml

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
		wantMatch    bool
		wantLoose    bool
		wantProblems int
	}{
		{"defaults", nil, true, false, 0},
		{"configured", pass.ParamSet{paramPaths: []any{"db/**"}}, true, true, 0},
		{"wrong type", pass.ParamSet{paramPaths: 4}, false, false, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.paths.Match("db/migrations/001.sql") != testCase.wantMatch ||
				got.paths.Match("db/001.sql") != testCase.wantLoose ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{paramPaths}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
