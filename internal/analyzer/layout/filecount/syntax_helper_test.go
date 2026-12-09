package filecount

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func goSyntax(files map[string]string) *syntax.Cache {
	cache := astcache.New()
	var sources []syntax.Source
	for name, content := range files {
		if filepath.Ext(name) != ".go" {
			continue
		}
		_, _ = cache.Parse(name, []byte(content))
		sources = append(sources, syntax.Source{Path: name, Content: []byte(content)})
	}
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: sources,
			Read: func(name string) ([]byte, bool) {
				content, ok := files[name]
				return []byte(content), ok
			},
			Module: func() string { return "" },
		},
	)
}

func goUnit(t *testing.T, src string) *syntax.File {
	t.Helper()

	file, ok := goSyntax(map[string]string{"s.go": src}).Get("s.go")
	if !ok {
		t.Fatal("no summary for s.go")
	}
	return file
}
