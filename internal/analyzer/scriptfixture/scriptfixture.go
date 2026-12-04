package scriptfixture

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
)

func RunChild(args []string, exit func(int)) bool {
	return tssyntax.RunChild(args, exit) || treesyntax.RunChild(args, exit)
}

func Context(t *testing.T, contents map[string]string) *pass.Context {
	t.Helper()
	sources := make([]syntax.Source, 0, len(contents))
	changed := make([]pass.FileChange, 0, len(contents))
	for path, content := range contents {
		isTest := strings.Contains(path, ".test.") || strings.HasSuffix(path, "_test.py")
		sources = append(sources, syntax.Source{
			Path: path, IsTest: isTest, Content: []byte(content),
		})
		changed = append(changed, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: isTest,
		})
	}
	slices.SortFunc(changed, func(left, right pass.FileChange) int {
		return strings.Compare(left.Path, right.Path)
	})
	cache := syntax.NewCache(
		[]syntax.Provider{tssyntax.New(), treesyntax.New()},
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
