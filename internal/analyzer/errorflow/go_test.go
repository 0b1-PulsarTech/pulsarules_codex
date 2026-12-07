package errorflow

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func TestAnalyzeGoPanic(t *testing.T) {
	t.Parallel()

	const (
		lib     = "package lib\n\nfunc run() {\n\tpanic(\"x\")\n}\n"
		entry   = "package main\n\nfunc main() {\n\tpanic(\"x\")\n}\n"
		above   = "package lib\n\nfunc run() {\n\t// panic: init guard\n\tpanic(\"x\")\n}\n"
		inline  = "package lib\n\nfunc run() {\n\tpanic(\"x\") // panic: init guard\n}\n"
		nested  = "package lib\n\nfunc run() {\n\tdefer func() {\n\t\tpanic(\"x\")\n\t}()\n}\n"
		shadow  = "package lib\n\nfunc run() {\n\tx.panic(\"x\")\n}\n"
		testPkg = "package lib\n\nfunc TestRun() {\n\tpanic(\"x\")\n}\n"
		repanic = "package lib\n\nfunc rePanic(recovered any) {\n\tpanic(recovered)\n}\n"
		abort   = "package lib\n\nfunc abort() {\n\tpanic(http.ErrAbortHandler)\n}\n"
		must    = "package lib\n\nfunc MustRun() {\n\tpanic(\"x\")\n}\n"
	)
	testCases := []struct {
		name      string
		path      string
		text      string
		generated bool
		want      []string
	}{
		{name: "library panic", path: "lib/a.go", text: lib, want: []string{"lib/a.go:4"}},
		{name: "package main", path: "cmd/a.go", text: entry},
		{name: "tag on line above", path: "lib/a.go", text: above},
		{name: "tag on the line", path: "lib/a.go", text: inline},
		{name: "closure panic", path: "lib/a.go", text: nested, want: []string{"lib/a.go:5"}},
		{name: "method named panic", path: "lib/a.go", text: shadow},
		{name: "test file", path: "lib/a_test.go", text: testPkg},
		{name: "generated file", path: "lib/a.go", text: lib, generated: true},
		{name: "re-panic of a handed in value", path: "lib/a.go", text: repanic},
		{name: "http abort sentinel", path: "lib/a.go", text: abort},
		{name: "Must function", path: "lib/a.go", text: must},
		{name: "dbtest helper package", path: "internal/dbtest/a.go", text: lib},
		{name: "tests tree", path: "tests/internal/a.go", text: lib},
		{name: "genfixtures tree", path: "libs/genfixtures/a.go", text: lib},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			change := pass.FileChange{Path: testCase.path, Generated: testCase.generated}
			ctx := goContext(t, change, testCase.text)
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("spots = %v, want %v", got, testCase.want)
			}
		})
	}
}

func goContext(t *testing.T, change pass.FileChange, text string) *pass.Context {
	t.Helper()

	path := change.Path
	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(text)); err != nil {
		t.Fatalf("parse: %v", err)
	}
	contents := fstest.MapFS{path: &fstest.MapFile{Data: []byte(text)}}
	provider := source.NewFSProvider(contents, "", source.SkipSet{})
	change.Extension = filepath.Ext(path)
	change.IsTest = testfile.Defaults().IsTest(path)
	return &pass.Context{
		ChangedFiles: []pass.FileChange{change},
		Sources:      provider,
		Syntax: syntax.NewCache(
			[]syntax.Provider{gosyntax.New(cache)},
			syntax.Corpus{
				Sources: []syntax.Source{{Path: path}}, Read: provider.Read,
				Module: func() string { return "" },
			},
		),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: pass.ParamSet{"edges": []any{}}},
		}},
	}
}

func TestAnalyzeGoPanicWithoutEdges(t *testing.T) {
	t.Parallel()

	const (
		lib   = "package lib\n\nfunc run() {\n\tpanic(\"x\")\n}\n"
		entry = "package main\n\nfunc main() {\n\tpanic(\"x\")\n}\n"
		above = "package lib\n\nfunc run() {\n\t// panic: init guard\n\tpanic(\"x\")\n}\n"
	)
	testCases := []struct {
		name string
		path string
		text string
		want []string
	}{
		{name: "library panic", path: "lib/a.go", text: lib, want: []string{"lib/a.go:4"}},
		{name: "package main", path: "cmd/a.go", text: entry},
		{name: "tagged panic", path: "lib/a.go", text: above},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(t, pass.FileChange{Path: testCase.path}, testCase.text)
			delete(ctx.Config.Analyzers[ID].Params, paramEdges)
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("spots = %v, want %v", got, testCase.want)
			}
		})
	}
}
