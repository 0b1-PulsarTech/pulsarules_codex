package langfixture

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func Context(t *testing.T, contents map[string]string) *pass.Context {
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
	mapFS := make(fstest.MapFS, len(contents))
	for path, content := range contents {
		mapFS[path] = &fstest.MapFile{Data: []byte(content)}
	}
	return &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: classifier,
		Syntax:         cache,
		ChangedFiles:   changed,
	}
}

func Spots(hits []finding.Finding) []string {
	spots := make([]string, 0, len(hits))
	for _, hit := range hits {
		spots = append(spots, fmt.Sprintf("%s:%d", hit.File, hit.Line))
	}
	slices.Sort(spots)
	return spots
}
