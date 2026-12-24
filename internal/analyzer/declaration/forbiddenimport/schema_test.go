package forbiddenimport

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantImports  []string
		wantTests    bool
		wantProblems int
	}{
		{"defaults", nil, nil, true, 0},
		{
			"configured",
			pass.ParamSet{paramImports: "acme/old, acme/legacy", paramAllowTests: false},
			[]string{"acme/old", "acme/legacy"},
			false, 0,
		},
		{"wrong type", pass.ParamSet{paramAllowTests: "maybe"}, nil, true, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(importNames(got.imports), testCase.wantImports) ||
				got.isTestAllowed != testCase.wantTests ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramImports, paramAllowOnly, paramAllowTests, pass.ParamTestSupport}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}

func importNames(entries []banlist.Entry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	return names
}
