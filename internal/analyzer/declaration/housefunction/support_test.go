package housefunction

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func contextWith(t *testing.T, files map[string]string) *pass.Context {
	t.Helper()
	classifier := testfile.Defaults()
	mapFS := make(fstest.MapFS, len(files))
	sources := make([]syntax.Source, 0, len(files))
	changed := make([]pass.FileChange, 0, len(files))
	astCache := astcache.New()
	for path, content := range files {
		raw := []byte(content)
		mapFS[path] = &fstest.MapFile{Data: raw}
		isTest := classifier.IsTest(path)
		sources = append(sources, syntax.Source{Path: path, IsTest: isTest})
		changed = append(changed, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: isTest,
		})
		if strings.HasSuffix(path, ".go") {
			if _, err := astCache.Parse(path, raw); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
		}
	}
	slices.SortFunc(sources, func(left, right syntax.Source) int {
		return strings.Compare(left.Path, right.Path)
	})
	slices.SortFunc(changed, func(left, right pass.FileChange) int {
		return strings.Compare(left.Path, right.Path)
	})
	cache := syntax.NewCache(
		[]syntax.Provider{
			gosyntax.New(astCache), tssyntax.New(), treesyntax.New(), dartsyntax.New(),
		},
		syntax.Corpus{
			Sources: sources,
			Read: func(path string) ([]byte, bool) {
				content, ok := files[path]
				return []byte(content), ok
			},
			Module: func() string { return "" },
		},
	)
	return &pass.Context{
		Syntax:         cache,
		ChangedFiles:   changed,
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: classifier,
	}
}

func withHome(homePath, homeText, changedText string) map[string]string {
	const changedPath = "src/app.mjs"
	return map[string]string{homePath: homeText, changedPath: changedText}
}

func configured(ctx *pass.Context, params pass.ParamSet) *pass.Context {
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	return ctx
}

func oneHome(home string, extra map[string]any) pass.ParamSet {
	entry := map[string]any{"home": home}
	maps.Copy(entry, extra)
	return pass.ParamSet{paramHomes: []any{entry}}
}

func singleHome(home string) pass.ParamSet { return oneHome(home, nil) }

func findingsOf(t *testing.T, files map[string]string, params pass.ParamSet) []finding.Finding {
	t.Helper()
	return NewAnalyzer().Analyze(configured(contextWith(t, files), params))
}

func spots(found []finding.Finding) []string {
	out := make([]string, 0, len(found))
	for _, hit := range found {
		out = append(out, fmt.Sprintf("%s:%d", hit.File, hit.Line))
	}
	return out
}

func hasDart(files map[string]string) bool {
	for path := range files {
		if strings.HasSuffix(path, ".dart") {
			return true
		}
	}
	return false
}
