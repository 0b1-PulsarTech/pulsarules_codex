package golangcilint

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestExtractGolangciConfigPath(t *testing.T) {
	t.Parallel()

	withParams := func(params map[string]any) *pass.Context {
		return &pass.Context{Config: &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{"golangci-lint": {Params: params}},
		}}
	}

	testCases := []struct {
		name string
		ctx  *pass.Context
		want string
	}{
		{
			name: "configured path wins",
			ctx:  withParams(map[string]any{"config_path": "build/.golangci.yml"}),
			want: "build/.golangci.yml",
		},
		{
			name: "analyzer absent from the config",
			ctx: &pass.Context{Config: &pass.AnalysisConfig{
				Analyzers: map[string]pass.AnalyzerConfig{},
			}},
			want: "",
		},
		{name: "param absent", ctx: withParams(map[string]any{}), want: ""},
		{name: "nil config does not panic", ctx: &pass.Context{}, want: ""},
		{name: "nil params", ctx: withParams(nil), want: ""},
		{
			name: "wrong type degrades to empty rather than panicking",
			ctx:  withParams(map[string]any{"config_path": 42}),
			want: "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := extractGolangciConfigPath(testCase.ctx); got != testCase.want {
				t.Errorf("extractGolangciConfigPath() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_ReportsUnavailableWithoutBinary(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer("/nonexistent/golangci-lint")
	ctx := &pass.Context{
		ProjectDir: t.TempDir(),
		Config:     &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{}},
	}
	if findings := analyzer.Analyze(ctx); len(findings) != 0 {
		t.Fatalf("got %d findings, want 0: %+v", len(findings), findings)
	}
	want := []finding.Unavailable{{Analyzer: ID, Reason: "binary not found"}}
	if got := ctx.NotRun.Items(); !slices.Equal(got, want) {
		t.Fatalf("NotRun = %v, want %v", got, want)
	}
}

func TestAnalyzer_EmptyPathIsNotUnavailable(t *testing.T) {
	t.Parallel()

	ctx := &pass.Context{ProjectDir: t.TempDir()}
	if got := NewAnalyzer("").Analyze(ctx); len(got) != 0 || len(ctx.NotRun.Items()) != 0 {
		t.Fatalf("empty path: findings %v, not-run %v, want none", got, ctx.NotRun.Items())
	}
}
