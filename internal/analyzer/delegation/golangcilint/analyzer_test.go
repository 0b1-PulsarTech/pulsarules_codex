package golangcilint

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyzer_ReportsUnavailableWithoutBinary(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer("/nonexistent/golangci-lint", withoutVXC())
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
	if got := NewAnalyzer(
		"",
		withoutVXC(),
	).Analyze(ctx); len(got) != 0 ||
		len(ctx.NotRun.Items()) != 0 {
		t.Fatalf("empty path: findings %v, not-run %v, want none", got, ctx.NotRun.Items())
	}
}
