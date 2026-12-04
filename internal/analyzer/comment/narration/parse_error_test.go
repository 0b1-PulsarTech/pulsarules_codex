package narration

import (
	"context"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type failingParser struct{}

func (failingParser) Languages() []language.ID {
	return []language.ID{language.Go, language.TypeScript, language.Dart, language.Python}
}

func (failingParser) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		files[src.Path] = &syntax.File{Path: src.Path, ParseError: "line 1: broken"}
	}
	return files, nil
}

func TestAnalyze_FileThatDoesNotParse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		src  string
	}{
		{"go", "a.go", "package a\n\nfunc broken( {\n// used to be a loop\n"},
		{"typescript", "a.ts", "function broken( {\n// used to be a loop\n"},
		{"dart", "a.dart", "void broken( {\n// used to be a loop\n"},
		{"python", "a.py", "def broken(:\n# used to be a loop\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			read := func(string) ([]byte, bool) { return []byte(testCase.src), true }
			ctx := &pass.Context{
				ChangedFiles: []pass.FileChange{
					{Path: testCase.path, Extension: language.Extension(testCase.path)},
				},
				Syntax: syntax.NewCache(
					[]syntax.Provider{failingParser{}},
					syntax.Corpus{Sources: []syntax.Source{{Path: testCase.path}}, Read: read},
				),
			}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != 1 {
				t.Fatalf("findings = %d, want 1: %+v", len(got), got)
			}
		})
	}
}
