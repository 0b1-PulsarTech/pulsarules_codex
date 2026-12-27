package dartfixture

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func Context(t *testing.T, contents map[string]string) *pass.Context {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	sources := make([]syntax.Source, 0, len(contents))
	changed := make([]pass.FileChange, 0, len(contents))
	for path, content := range contents {
		isTest := strings.HasSuffix(path, "_test.dart")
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
		[]syntax.Provider{dartsyntax.New()},
		syntax.Corpus{
			Sources: sources,
			Read: func(path string) ([]byte, bool) {
				content, ok := contents[path]
				return []byte(content), ok
			},
			Module: func() string { return "" },
		},
	)
	if _, ok := cache.Get(changed[0].Path); !ok {
		t.Skip("dart helper cannot be built here")
	}
	mapFS := make(fstest.MapFS, len(contents))
	for path, content := range contents {
		mapFS[path] = &fstest.MapFile{Data: []byte(content)}
	}
	return &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: testfile.Defaults(),
		Syntax:         cache,
		ChangedFiles:   changed,
	}
}
