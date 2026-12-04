package singleuse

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
	const source = `const _once = 1;
final _items = <int>[1];
int _count = 0;
int _shared = 0;
int _fromField = 4;
int publicName = 5;
final _limit = 9;
int first() {
  const local = 2;
  final temp = _items.length;
  return _once + local + temp + _shared + _limit;
}
int bump() => _count + _count + _shared;
class Thing {
  final int _field = _fromField;
  int other() => _fromField;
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
	symbols := make([]string, 0, len(got))
	for _, hit := range got {
		symbols = append(symbols, hit.Symbol)
	}
	want := []string{"_once", "_count", "_limit"}
	if !slices.Equal(symbols, want) {
		t.Fatalf("symbols = %q, want %q", symbols, want)
	}
}
