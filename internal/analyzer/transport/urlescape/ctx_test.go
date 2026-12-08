package urlescape

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func contextOf(t *testing.T, contents map[string]string) *pass.Context {
	t.Helper()
	classifier := testfile.Defaults()
	goCache := astcache.New()
	sources := make([]syntax.Source, 0, len(contents))
	changed := make([]pass.FileChange, 0, len(contents))
	for path, content := range contents {
		isTest := classifier.IsTest(path)
		if filepath.Ext(path) == ".go" {
			if _, err := goCache.Parse(path, []byte(content)); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
		}
		sources = append(
			sources,
			syntax.Source{Path: path, IsTest: isTest, Content: []byte(content)},
		)
		changed = append(changed, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: isTest,
		})
	}
	cache := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(goCache), tssyntax.New(), treesyntax.New()},
		syntax.Corpus{
			Sources: sources,
			Read: func(path string) ([]byte, bool) {
				content, ok := contents[path]
				return []byte(content), ok
			},
			Module: func() string { return "" },
		},
	)
	return &pass.Context{Syntax: cache, ChangedFiles: changed}
}

func spots(t *testing.T, contents map[string]string) []string {
	t.Helper()
	return langfixture.Spots(NewAnalyzer().Analyze(contextOf(t, contents)))
}
