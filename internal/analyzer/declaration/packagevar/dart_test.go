package packagevar

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart_ModuleLogger(t *testing.T) {
	t.Parallel()
	const source = `final _log = Logger('orders');
final cache = Cache('orders');
var current = Logger('other');
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Symbol)
	}
	if want := []string{"cache", "current"}; !slices.Equal(got, want) {
		t.Fatalf("symbols = %q, want %q", got, want)
	}
}

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `const limit = 3;
final items = <int>[1];
final label = 'fixed';
final stamp = DateTime.now();
int total = 0;
String? last;
var _cache = <String, int>{};
class Counter {
  static int shared = 0;
  int own = 0;
}
int area() {
  var local = 1;
  return limit * local;
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Symbol)
	}
	if want := []string{"items", "stamp", "total", "last", "_cache"}; !slices.Equal(got, want) {
		t.Fatalf("symbols = %q, want %q", got, want)
	}
}
