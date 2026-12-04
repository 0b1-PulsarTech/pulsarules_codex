package bodyheader

import (
	"os/exec"
	"slices"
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
	const source = `int plain() {
  // first
  // second
  return 1;
}
int fine() {
  // one line
  return 1;
}
int arrow() => [
  // first
  // second
  1,
].length;
void host() {
  final run = () {
    // first
    // second
    return 1;
  };
  run();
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
	lines := make([]int, 0, len(got))
	for _, found := range got {
		lines = append(lines, found.Line)
	}
	want := []int{2, 17}
	if !slices.Equal(lines, want) {
		t.Fatalf("finding lines = %v, want %v: %+v", lines, want, got)
	}
}
