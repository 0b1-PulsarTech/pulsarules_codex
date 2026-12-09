package arch

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func goSyntax(dir, module string) *syntax.Cache {
	sources := newSources(dir)
	cache := astcache.New()
	var corpus []syntax.Source
	sources.Walk(func(file, ext string) bool {
		if ext == ".go" {
			file = filepath.ToSlash(file)
			content, _ := sources.Read(file)
			_, _ = cache.Parse(file, content)
			corpus = append(corpus, syntax.Source{Path: file, Content: content})
		}
		return true
	})
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{Sources: corpus, Read: sources.Read, Module: func() string { return module }},
	)
}

func goGraph(t *testing.T, dir, module string) importGraph {
	t.Helper()

	graph := newImportGraph()
	ctx := &pass.Context{ProjectDir: dir, Sources: newSources(dir), Syntax: goSyntax(dir, module)}
	addGoEdges(ctx, &graph, module)
	return graph
}
