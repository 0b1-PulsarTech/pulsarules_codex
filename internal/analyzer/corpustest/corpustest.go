package corpustest

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type Corpus struct {
	Cache   *astcache.Cache
	Paths   []string
	Summary *syntax.Cache
}

func NewSyntheticCorpus(t *testing.T, synthetic map[string]string) Corpus {
	t.Helper()

	contents := make(map[string][]byte, len(synthetic))
	paths := make([]string, 0, len(synthetic))
	for path, content := range synthetic {
		contents[path] = []byte(content)
		paths = append(paths, path)
	}
	slices.Sort(paths)

	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		if _, parseErr := cache.Parse(path, contents[path]); parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		sources = append(
			sources,
			syntax.Source{Path: path, IsTest: strings.HasSuffix(path, "_test.go")},
		)
	}
	read := func(path string) ([]byte, bool) { return contents[path], true }
	summary := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{Sources: sources, Read: read, Module: func() string { return "" }},
	)
	return Corpus{Cache: cache, Paths: paths, Summary: summary}
}

func (corpus Corpus) Changes() []pass.FileChange {
	changes := make([]pass.FileChange, 0, len(corpus.Paths))
	for _, path := range corpus.Paths {
		changes = append(changes, pass.FileChange{
			Path: path, Extension: ".go", IsTest: strings.HasSuffix(path, "_test.go"),
		})
	}
	return changes
}

func (corpus Corpus) Context() *pass.Context {
	return &pass.Context{
		ASTCache: corpus.Cache, Syntax: corpus.Summary, ChangedFiles: corpus.Changes(),
	}
}
