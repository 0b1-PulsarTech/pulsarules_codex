package unusedexport

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type fixtureSpec struct {
	files                      map[string]string
	changed, parsed, generated []string
	params                     pass.ParamSet
}

func spotsOf(t *testing.T, spec fixtureSpec) []string {
	t.Helper()
	return langfixture.Spots(runAnalyzer(t, spec))
}

func runAnalyzer(t *testing.T, spec fixtureSpec) []finding.Finding {
	t.Helper()
	ctx := fixtureContext(t, spec)
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: spec.params},
	}}
	return NewAnalyzer().Analyze(ctx)
}

func fixtureContext(t *testing.T, spec fixtureSpec) *pass.Context {
	t.Helper()
	if hasSuffix(spec.files, ".dart") {
		ctx := dartfixture.Context(t, spec.files)
		ctx.Sources = source.NewFSProvider(sourceFS(spec.files), "", source.SkipSet{})
		return ctx
	}
	if hasSuffix(spec.files, ".go") {
		return goContext(t, spec)
	}
	cache := syntax.NewCache([]syntax.Provider{tssyntax.New(), treesyntax.New()}, corpusOf(spec))
	return &pass.Context{
		Sources:      source.NewFSProvider(sourceFS(spec.files), "", source.SkipSet{}),
		Syntax:       cache,
		ChangedFiles: changedOf(t, spec),
	}
}

func hasSuffix(files map[string]string, suffix string) bool {
	for path := range files {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func sourceFS(files map[string]string) fstest.MapFS {
	mapFS := make(fstest.MapFS, len(files))
	for path, content := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(content)}
	}
	return mapFS
}

func chosenPaths(spec fixtureSpec, preferred, fallback []string) []string {
	if len(preferred) > 0 {
		return preferred
	}
	if len(fallback) > 0 {
		return fallback
	}
	paths := make([]string, 0, len(spec.files))
	for path := range spec.files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

func changedOf(t *testing.T, spec fixtureSpec) []pass.FileChange {
	t.Helper()
	paths := chosenPaths(spec, nil, spec.changed)
	classifier := testfile.Defaults()
	changes := make([]pass.FileChange, 0, len(paths))
	for _, path := range paths {
		if _, ok := spec.files[path]; !ok {
			t.Fatalf("changed path %q has no source", path)
		}
		changes = append(changes, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: classifier.IsTest(path),
			Generated: slices.Contains(spec.generated, path),
		})
	}
	return changes
}

func corpusOf(spec fixtureSpec) syntax.Corpus {
	classifier := testfile.Defaults()
	paths := chosenPaths(spec, spec.parsed, spec.changed)
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{
			Path: path, IsTest: classifier.IsTest(path), Content: []byte(spec.files[path]),
		})
	}
	return syntax.Corpus{
		Sources: sources,
		Read: func(path string) ([]byte, bool) {
			content, ok := spec.files[path]
			return []byte(content), ok
		},
		Module: func() string { return "example.com/app" },
	}
}

func goContext(t *testing.T, spec fixtureSpec) *pass.Context {
	t.Helper()
	corpus := corpusOf(spec)
	astCache := astcache.New()
	for _, item := range corpus.Sources {
		if filepath.Ext(item.Path) != ".go" {
			continue
		}
		if _, err := astCache.Parse(item.Path, item.Content); err != nil {
			t.Fatalf("parse %s: %v", item.Path, err)
		}
	}
	return &pass.Context{
		Sources:      source.NewFSProvider(sourceFS(spec.files), "", source.SkipSet{}),
		Syntax:       syntax.NewCache([]syntax.Provider{gosyntax.New(astCache)}, corpus),
		ChangedFiles: changedOf(t, spec),
	}
}
