package typecollision

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func goContext(t *testing.T, files map[string]string) *pass.Context {
	t.Helper()

	mapFS := make(fstest.MapFS, len(files))
	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
		sources = append(sources, syntax.Source{Path: path})
		if strings.HasSuffix(path, ".go") {
			_, _ = cache.Parse(path, []byte(src))
		}
	}
	slices.SortFunc(sources, func(left, right syntax.Source) int {
		return strings.Compare(left.Path, right.Path)
	})
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: sources,
			Read: func(path string) ([]byte, bool) {
				file, ok := mapFS[path]
				if !ok {
					return nil, false
				}
				return file.Data, true
			},
			Module: func() string { return "" },
		},
	)
	return &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		Syntax:         units,
		TestClassifier: testfile.Defaults(),
	}
}
