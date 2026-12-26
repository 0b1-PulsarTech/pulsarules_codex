package messageshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantProper   []string
		wantProblems int
	}{
		{name: "defaults"},
		{
			name:       "list",
			raw:        pass.ParamSet{paramProperNames: []any{"Dify", "Acme Tools"}},
			wantProper: []string{"Dify", "Acme Tools"},
		},
		{
			name:       "comma string",
			raw:        pass.ParamSet{paramProperNames: "Dify, Acme Tools"},
			wantProper: []string{"Dify", "Acme Tools"},
		},
		{
			name:         "wrong type",
			raw:          pass.ParamSet{paramProperNames: []any{1}},
			wantProblems: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.properNames, testCase.wantProper) ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramProperNames, pass.ParamTestSupport}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q, want %q", got, want)
	}
	if got := desc.PerPathNames(); !slices.Equal(got, []string{paramProperNames}) {
		t.Fatalf("per path params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}

func TestProperNamesPathOverride(t *testing.T) {
	t.Parallel()

	const source = "def run():\n    ValidationError(\"Dify url is required.\")\n"
	overridden := pass.NewOverride([]string{"app/**"}, map[string]pass.OverrideConfig{
		ID: {Params: map[string]any{paramProperNames: []any{"Dify"}}},
	})
	testCases := []struct {
		name string
		path string
		want string
	}{
		{name: "covered path uses proper names", path: "app/a.py", want: wantPunctuation},
		{name: "other path keeps base params", path: "lib/a.py", want: wantBoth},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: source})
			ctx.Config = &pass.AnalysisConfig{Overrides: []pass.Override{overridden}}
			hits := NewAnalyzer().Analyze(ctx)
			checkShape(t, hits, testCase.path, 2, testCase.want)
		})
	}
}
