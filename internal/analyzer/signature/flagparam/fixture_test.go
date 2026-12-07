package flagparam

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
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

type spotCase struct {
	name  string
	files map[string]string
	want  []string
}

func runSpotCases(t *testing.T, testCases []spotCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := langfixture.Spots(NewAnalyzer().Analyze(contextOf(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("spots = %v, want %v", got, testCase.want)
			}
		})
	}
}

func contextOf(t *testing.T, contents map[string]string) *pass.Context {
	t.Helper()

	goCache := astcache.New()
	providers := []syntax.Provider{gosyntax.New(goCache), tssyntax.New(), treesyntax.New()}
	files := fstest.MapFS{}
	sources := make([]syntax.Source, 0, len(contents))
	changed := make([]pass.FileChange, 0, len(contents))
	for path, text := range contents {
		switch filepath.Ext(path) {
		case ".go":
			if _, err := goCache.Parse(path, []byte(text)); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
		case ".dart":
			requireDart(t)
			providers = append(providers, dartsyntax.New())
		}
		files[path] = &fstest.MapFile{Data: []byte(text)}
		isTest := testfile.Defaults().IsTest(path)
		sources = append(sources, syntax.Source{Path: path, IsTest: isTest, Content: []byte(text)})
		changed = append(changed, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: isTest,
		})
	}
	slices.SortFunc(changed, func(left, right pass.FileChange) int {
		return strings.Compare(left.Path, right.Path)
	})
	provider := source.NewFSProvider(files, "", source.SkipSet{})
	return &pass.Context{
		ChangedFiles: changed,
		Sources:      provider,
		Syntax: syntax.NewCache(providers, syntax.Corpus{
			Sources: sources, Read: provider.Read, Module: func() string { return "" },
		}),
	}
}

func requireDart(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
}
