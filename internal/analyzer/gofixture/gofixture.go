package gofixture

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TypeCheck(tb testing.TB, fset *token.FileSet, file *ast.File) {
	tb.Helper()
	config := types.Config{}
	if _, err := config.Check("foo", fset, []*ast.File{file}, nil); err != nil {
		tb.Fatalf("test input does not compile: %v", err)
	}
}

func Context(tb testing.TB, files map[string]string) *pass.Context {
	tb.Helper()
	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(files))
	changed := make([]pass.FileChange, 0, len(files))
	for path, content := range files {
		if _, err := cache.Parse(path, []byte(content)); err != nil {
			tb.Fatal(err)
		}
		sources = append(sources, syntax.Source{Path: path})
		changed = append(changed, pass.FileChange{
			Path: path, Extension: ".go", IsTest: strings.HasSuffix(path, "_test.go"),
		})
	}
	slices.SortFunc(changed, func(left, right pass.FileChange) int {
		return strings.Compare(left.Path, right.Path)
	})
	return &pass.Context{
		Syntax: syntax.NewCache(
			[]syntax.Provider{gosyntax.New(cache)},
			syntax.Corpus{
				Sources: sources,
				Read:    func(path string) ([]byte, bool) { return []byte(files[path]), true },
				Module:  func() string { return "" },
			},
		),
		ChangedFiles: changed,
	}
}

func SummariesWithContent(
	tb testing.TB, cache *astcache.Cache, path string, content []byte,
) *syntax.Cache {
	tb.Helper()
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    func(string) ([]byte, bool) { return content, true },
			Module:  func() string { return "" },
		},
	)
}

func Summaries(tb testing.TB, cache *astcache.Cache, path string) *syntax.Cache {
	tb.Helper()
	read := func(string) ([]byte, bool) { return nil, true }
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
}
