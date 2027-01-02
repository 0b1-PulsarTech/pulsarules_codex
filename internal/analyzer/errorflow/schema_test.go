package errorflow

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
		wantRoot     string
		wantTags     int
		wantEdges    []string
		wantProblems int
	}{
		{"defaults", nil, "DomainError", 4, nil, 0},
		{
			"configured",
			pass.ParamSet{
				paramEdges: []string{"lib/a.dart  # edge: why"}, paramDomainRoot: "Failure",
				paramAllowTags: "// ok:",
			},
			"Failure", 1,
			[]string{"lib/a.dart  # edge: why"},
			0,
		},
		{"wrong type", pass.ParamSet{paramDomainRoot: 5}, "DomainError", 4, nil, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.domainRoot != testCase.wantRoot || len(got.allowTags) != testCase.wantTags ||
				!slices.Equal(got.edges, testCase.wantEdges) ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{
		paramEdges, paramDomainRoot, paramAllowTags, paramNeverThrow, pass.ParamExtensions,
		paramWarnLanguages, pass.ParamTestSupport,
	}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
