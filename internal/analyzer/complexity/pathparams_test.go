package complexity

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gofixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

func analyzeMessages(ctx *pass.Context) []string {
	got := NewAnalyzer().Analyze(ctx)
	messages := make([]string, 0, len(got))
	for _, finding := range got {
		messages = append(messages, finding.Message)
	}
	return messages
}

func TestAnalyze_PerPathParams(t *testing.T) {
	t.Parallel()

	const source = "package foo\nfunc f(a, b, c, d, e, g int) {}\n"
	const flagged = "f has 6 parameters, max 5"
	const first, second = "acme/a.go", "acme/b.go"
	testCases := []struct {
		name  string
		files []string
		want  map[string][]string
	}{
		{
			name: "no override flags both files",
			want: map[string][]string{first: {flagged}, second: {flagged}},
		},
		{
			name:  "override silences only its file",
			files: []string{first},
			want:  map[string][]string{first: {}, second: {flagged}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cfg := &pass.AnalysisConfig{}
			if len(testCase.files) > 0 {
				cfg.Overrides = []pass.Override{{
					Files: glob.CompileSet(testCase.files),
					Analyzers: map[string]pass.OverrideConfig{
						ID: {Params: map[string]any{paramMaxParams: 6}},
					},
				}}
			}
			for path, want := range testCase.want {
				cache := astcache.New()
				if _, err := cache.Parse(path, []byte(source)); err != nil {
					t.Fatalf("parse: %v", err)
				}
				ctx := &pass.Context{
					Config:       cfg,
					Syntax:       gofixture.Summaries(t, cache, path),
					ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
				}
				if got := analyzeMessages(ctx); !slices.Equal(got, want) {
					t.Fatalf("%s: messages = %q, want %q", path, got, want)
				}
			}
		})
	}
}
