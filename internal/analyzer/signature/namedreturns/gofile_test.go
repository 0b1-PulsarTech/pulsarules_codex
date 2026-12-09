package namedreturns

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func goContext(t *testing.T, source string) *pass.Context {
	t.Helper()

	const path = "foo.go"
	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    func(string) ([]byte, bool) { return []byte(source), true },
			Module:  func() string { return "" },
		},
	)
	return &pass.Context{
		Syntax:       units,
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
	}
}

func analyzeSource(t *testing.T, source string) []finding.Finding {
	t.Helper()

	return NewAnalyzer().Analyze(goContext(t, source))
}
