package flagparam

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyzeTestSupportParam(t *testing.T) {
	t.Parallel()

	const source = "package pkg\n\nfunc Helper(on bool) {\n\tif on {\n\t}\n}\n\nfunc use() { Helper(true) }\n"
	testCases := []struct {
		name   string
		params pass.ParamSet
		want   []string
	}{
		{name: "default globs leave the path judged", want: []string{"pkg/support/a.go:3"}},
		{
			name:   "configured glob judges the path like a test file",
			params: pass.ParamSet{"test_support": []any{"**/support/**"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextOf(t, map[string]string{"pkg/support/a.go": source})
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				ID: {Enabled: true, Params: testCase.params},
			}}
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("spots = %v, want %v", got, testCase.want)
			}
		})
	}
}
