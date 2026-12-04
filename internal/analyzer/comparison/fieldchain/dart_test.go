package fieldchain

import (
	"os/exec"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	const source = `bool same(A a, A b) =>
    a.x == b.x && a.y == b.y && a.z == b.z;
bool pair(A a, A b) => a.x == b.x && a.y == b.y;
bool differs(A a, A b) => a.x != b.x || a.y != b.y || a.z != b.z;
class A {
  @override
  bool operator ==(Object other) =>
      other is A && x == other.x && other.y == y && other.z == z;
}
`
	const path = "lib/src/a.dart"
	cache := syntax.NewCache(
		[]syntax.Provider{dartsyntax.New()},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path, Content: []byte(source)}},
			Read:    func(string) ([]byte, bool) { return []byte(source), true },
			Module:  func() string { return "" },
		},
	)
	if _, ok := cache.Get(path); !ok {
		t.Skip("dart helper cannot be built here")
	}
	ctx := &pass.Context{
		Syntax:       cache,
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".dart"}},
	}
	got := NewAnalyzer().Analyze(ctx)
	if len(got) != 2 || got[0].Line != 2 || got[1].Line != 4 {
		t.Fatalf("findings = %+v, want lines 2 and 4", got)
	}
}
