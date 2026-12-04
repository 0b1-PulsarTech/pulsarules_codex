package complexity

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type scriptsProvider struct{ numbers []syntax.Number }

func (scriptsProvider) Languages() []language.ID {
	return []language.ID{
		language.Dart, language.TypeScript, language.JavaScript, language.Svelte, language.Python,
	}
}

func (provider scriptsProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		files[src.Path] = &syntax.File{
			Path:     src.Path,
			Caps:     syntax.CapNumbers,
			Language: language.ForExtension(filepath.Ext(src.Path)).ID,
			Numbers:  provider.numbers,
		}
	}
	return files, nil
}

func scriptsContext(
	change pass.FileChange, params map[string]any, numbers []syntax.Number,
) *pass.Context {
	read := func(string) ([]byte, bool) { return nil, true }
	return &pass.Context{
		ChangedFiles: []pass.FileChange{change},
		Syntax: syntax.NewCache(
			[]syntax.Provider{scriptsProvider{numbers: numbers}},
			syntax.Corpus{Sources: []syntax.Source{{Path: change.Path}}, Read: read},
		),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			MagicID: {Enabled: true, Params: params},
		}},
	}
}

func TestMagicNumberAnalyzer_Scripts(t *testing.T) {
	t.Parallel()

	numbers := []syntax.Number{
		{Value: "250", Line: 1},
		{Value: "1", Line: 2},
		{Value: "7", Line: 3, Attr: "stroke-width"},
		{Value: "5", Line: 4, Attr: "min"},
	}
	testCases := []struct {
		name   string
		path   string
		isTest bool
		params map[string]any
		want   []int
	}{
		{"typescript is on by default", "src/a.ts", false, nil, []int{1, 4}},
		{"svelte is on by default", "src/A.svelte", false, nil, []int{1, 4}},
		{"javascript is on by default", "src/a.js", false, nil, []int{1, 4}},
		{"test file is skipped", "src/a.ts", true, nil, nil},
		{"type declaration file is skipped", "src/a.d.ts", false, nil, nil},
		{
			"allowed list applies",
			"src/a.ts", false,
			map[string]any{paramAllowedNumbers: []any{"250", "5", "1"}},
			nil,
		},
		{
			"exempt attributes replace the default list",
			"src/A.svelte", false,
			map[string]any{paramExemptAttributes: []any{"min"}},
			[]int{1, 3},
		},
		{"dart is on", "lib/a.dart", false, nil, []int{1, 4}},
		{"python is on", "src/a.py", false, nil, []int{1, 4}},
		{"python test file is skipped", "src/a.py", true, nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptsContext(
				pass.FileChange{
					Path:      testCase.path,
					Extension: filepath.Ext(testCase.path),
					IsTest:    testCase.isTest,
				},
				testCase.params,
				numbers,
			)
			var got []int
			for _, hit := range NewMagicNumberAnalyzer().Analyze(ctx) {
				got = append(got, hit.Line)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("lines = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDefaultExemptAttributes(t *testing.T) {
	t.Parallel()

	got := defaultExemptAttributes()
	for _, name := range []string{"stroke-width", "fill-opacity", "viewBox", "d"} {
		if !slices.Contains(got, name) {
			t.Fatalf("default exempt attributes miss %q: %v", name, got)
		}
	}
}
