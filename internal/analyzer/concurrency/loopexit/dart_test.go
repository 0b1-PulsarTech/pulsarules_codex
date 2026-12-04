package loopexit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `class Poller {
  Timer? _timer;
  StreamSubscription<int>? _sub;
  StreamSubscription<int>? _kept;
  void start(Stream<int> events) {
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {});
    _sub = events.listen((_) {});
    _kept = events.listen((_) {});
  }
  void stop() {
    _kept?.cancel();
  }
}
class Once {
  Timer? _once;
  void go() {
    _once = Timer(const Duration(seconds: 1), () {});
  }
}
void local(Stream<int> events) {
  final sub = events.listen((_) {});
  sub.cancel();
}
void leaky(Stream<int> events) {
  final sub = events.listen((_) {});
}
void kept(Stream<int> events, List<StreamSubscription<int>> bag) {
  final sub = events.listen((_) {});
  bag.add(sub);
}
void unbound(Stream<int> events) {
  events.listen((_) {});
}
void torn(Stream<int> events) {
  final sub = events.listen((_) {});
  guard(sub.cancel);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/poller.dart": source})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]int, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Line)
	}
	if want := []int{6, 7, 25}; !slices.Equal(got, want) {
		t.Fatalf("lines = %v, want %v", got, want)
	}
}
