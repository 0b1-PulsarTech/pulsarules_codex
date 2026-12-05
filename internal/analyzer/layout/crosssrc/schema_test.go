package crosssrc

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
		wantPackages []string
		wantExt      []string
		wantProblems int
	}{
		{"defaults", nil, nil, defaultExtensions(), 0},
		{
			"configured",
			pass.ParamSet{paramPackages: "app,core", pass.ParamExtensions: []any{".dart"}},
			[]string{"app", "core"},
			[]string{".dart"},
			0,
		},
		{"wrong type", pass.ParamSet{paramPackages: 4}, nil, defaultExtensions(), 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.packages, testCase.wantPackages) ||
				!slices.Equal(got.extensions, testCase.wantExt) ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramPackages, pass.ParamExtensions}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
