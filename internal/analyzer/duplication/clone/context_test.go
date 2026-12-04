package clone

import (
	"slices"
	"strings"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func mapOf(files map[string]string) fstest.MapFS {
	mapFS := make(fstest.MapFS, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
	}
	return mapFS
}

func goContext(files map[string]string) *pass.Context {
	mapFS := mapOf(files)
	cache := astcache.New()
	var sources []syntax.Source
	for path, src := range files {
		if !strings.HasSuffix(path, ".go") {
			continue
		}
		sources = append(sources, syntax.Source{Path: path})
		_, _ = cache.Parse(path, []byte(src))
	}
	slices.SortFunc(sources, func(left, right syntax.Source) int {
		return strings.Compare(left.Path, right.Path)
	})
	summary := syntax.NewCache([]syntax.Provider{gosyntax.New(cache)}, syntax.Corpus{
		Sources: sources,
		Read:    func(path string) ([]byte, bool) { return []byte(files[path]), true },
		Module:  func() string { return "" },
	})
	return &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: testfile.Defaults(),
		Syntax:         summary,
	}
}
