package unusedexport

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyze_OnlyChangedFilesAreJudged(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"src/a.ts": "export interface UsedElsewhere {}\n",
		"src/b.ts": "import type { UsedElsewhere } from './a';\nlet value: UsedElsewhere;\n",
		"src/c.ts": "export interface UntouchedUnused {}\n",
	}
	testCases := []struct {
		changed []string
		want    []string
	}{
		{[]string{"src/a.ts"}, nil},
		{[]string{"src/c.ts"}, []string{"src/c.ts:1"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.changed[0], func(t *testing.T) {
			t.Parallel()

			got := spotsOf(t, fixtureSpec{files: files, changed: testCase.changed})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_WithoutSourcesIsEmpty(t *testing.T) {
	t.Parallel()

	spec := fixtureSpec{files: map[string]string{
		"src/a.ts": "export interface SliceData {\n  total: number;\n}\n",
	}}
	ctx := fixtureContext(t, spec)
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true},
	}}
	ctx.Sources = nil
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("findings = %+v, want none without sources", got)
	}
}

func TestAnalyze_ModuleScopeCountsTheWholeRepository(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"liba/a.go": "package liba\n\nfunc OnlyThere() {}\n",
		"appb/b.go": "package appb\n\nvar _ = liba.OnlyThere\n",
	}
	ctx := fixtureContext(t, fixtureSpec{files: files, changed: []string{"liba/a.go"}})
	ctx.Workspace = ctx.Sources
	ctx.Sources = source.NewFSProvider(
		sourceFS(map[string]string{"liba/a.go": files["liba/a.go"]}), "", source.SkipSet{},
	)
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}
