package mixedreceiver

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type analyzeCase struct {
	name    string
	files   map[string]string
	changed []string
	params  pass.ParamSet
	want    []string
}

type fixture struct {
	files   map[string]string
	changed []string
	params  pass.ParamSet
}

func goContext(t *testing.T, spec fixture) *pass.Context {
	t.Helper()
	classifier := testfile.Defaults()
	astCache := astcache.New()
	mapFS := fstest.MapFS{}
	sources := make([]syntax.Source, 0, len(spec.files))
	for _, path := range slices.Sorted(maps.Keys(spec.files)) {
		content := []byte(spec.files[path])
		if _, err := astCache.Parse(path, content); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		mapFS[path] = &fstest.MapFile{Data: content}
		sources = append(sources, syntax.Source{
			Path: path, IsTest: classifier.IsTest(path), Content: content,
		})
	}
	changed := spec.changed
	if changed == nil {
		changed = slices.Sorted(maps.Keys(spec.files))
	}
	changes := make([]pass.FileChange, 0, len(changed))
	for _, path := range changed {
		changes = append(changes, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: classifier.IsTest(path),
		})
	}
	return &pass.Context{
		Sources: source.NewFSProvider(mapFS, "", source.SkipSet{}),
		Syntax: syntax.NewCache(
			[]syntax.Provider{gosyntax.New(astCache)},
			syntax.Corpus{
				Sources: sources,
				Module:  func() string { return "" },
				Read: func(path string) ([]byte, bool) {
					content, ok := spec.files[path]
					return []byte(content), ok
				},
			},
		),
		ChangedFiles:   changes,
		TestClassifier: classifier,
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: spec.params},
		}},
	}
}

func spots(t *testing.T, spec fixture) []string {
	t.Helper()
	found := NewAnalyzer().Analyze(goContext(t, spec))
	var got []string
	if len(found) > 0 {
		got = make([]string, 0, len(found))
	}
	for _, item := range found {
		got = append(got, fmt.Sprintf(
			"%s:%d:%s", filepath.ToSlash(item.File), item.Line, item.Message,
		))
	}
	return got
}

func checkSpots(t *testing.T, testCase analyzeCase) {
	t.Helper()
	got := spots(t, fixture{
		files: testCase.files, changed: testCase.changed, params: testCase.params,
	})
	if !slices.Equal(got, testCase.want) {
		t.Fatalf("got %q, want %q", got, testCase.want)
	}
}
