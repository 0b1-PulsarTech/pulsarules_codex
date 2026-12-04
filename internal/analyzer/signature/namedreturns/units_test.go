package namedreturns

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeUnits(t *testing.T) {
	t.Parallel()
	const source = `(int, int) bounds() => (1, 2);
(int low, int high) named() => (1, 2);
(String, int) mixed() => ('a', 1);
Future<(bool, bool)> flags() async => (true, false);
(int, String, int) spread() => (1, 'a', 2);
({int low, int high}) keyed() => (low: 1, high: 2);
class Range {
  (double, double) span() => (0, 1);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]int, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Line)
	}
	if want := []int{1, 4, 5, 8}; !slices.Equal(got, want) {
		t.Fatalf("lines = %v, want %v", got, want)
	}
}
