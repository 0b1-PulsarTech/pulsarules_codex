package forbiddencall

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestAnalyze_Go(t *testing.T) {
	t.Parallel()

	const source = "package a\n\nimport \"time\"\n\nfunc run() {\n\ttime.Sleep(1)\n\tsleep(2)\n}\n"
	cache := astcache.New()
	if _, err := cache.Parse("a.go", []byte(source)); err != nil {
		t.Fatal(err)
	}
	ctx := &pass.Context{
		ASTCache: cache,
		Syntax: syntax.NewCache(
			[]syntax.Provider{gosyntax.New(cache)},
			syntax.Corpus{
				Sources: []syntax.Source{{Path: "a.go"}},
				Read:    func(string) ([]byte, bool) { return []byte(source), true },
				Module:  func() string { return "" },
			},
		),
		ChangedFiles: []pass.FileChange{{Path: "a.go", Extension: ".go"}},
	}
	params := pass.ParamSet{paramCalls: []any{"time.Sleep"}}
	if got := spotsOf(t, ctx, params); !slices.Equal(got, []string{"a.go:6"}) {
		t.Fatalf("findings = %v", got)
	}
}
