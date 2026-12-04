package clock

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `void main() {
  test('waits', () async {
    await Future<void>.delayed(const Duration(seconds: 2));
    await Future.delayed(const Duration(seconds: 1));
    sleep(const Duration(seconds: 1));
  });
  test('fake', () {
    fakeAsync((async) {
      Future.delayed(const Duration(seconds: 1));
    });
  });
}
class Clocked {
  Clocked(this.now);
  final DateTime Function() now;
  final Duration Function() span = () => Duration.zero;
}
Future<void> yieldOnce() => Future<void>.delayed(Duration.zero);
`
	ctx := dartfixture.Context(t, map[string]string{
		"test/a_test.dart":   source,
		"lib/src/clock.dart": source,
	})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, fmt.Sprintf("%s:%d", hit.File, hit.Line))
	}
	want := []string{
		"lib/src/clock.dart:15", "lib/src/clock.dart:3", "lib/src/clock.dart:4",
		"lib/src/clock.dart:5",
		"test/a_test.dart:15", "test/a_test.dart:3", "test/a_test.dart:4", "test/a_test.dart:5",
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
