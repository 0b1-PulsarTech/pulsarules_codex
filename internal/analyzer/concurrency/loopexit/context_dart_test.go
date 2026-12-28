package loopexit

import (
	"slices"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDartContextRoots(t *testing.T) {
	t.Parallel()

	const source = `Future<void> late(String id, CancelToken token) async {}
Future<void> first(CancelToken token, String id) async {}
Future<void> optional(String id, [CancelToken? token]) async {}
Future<void> named(String id, {CancelToken? token}) async {}
Future<void> fresh(CancelToken token) async {
  final root = CancelToken();
  final tagged = CancelToken(); // detach: owned by the boot sequence
  final child = CancelToken(token);
}
Future<void> boot() async {
  final root = CancelToken();
}
Future<void> blank(CancelToken _) async {
  final root = CancelToken();
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/run.dart": source})
	var got []string
	for _, hit := range NewAnalyzer().Analyze(ctx) {
		if kind, ok := rootKind(hit); ok {
			got = append(got, kind+":"+strconv.Itoa(hit.Line))
		}
	}
	slices.Sort(got)
	want := []string{"fresh-root:6", "position:1"}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_DartAbstractMethodHasNoCancelPosition(t *testing.T) {
	t.Parallel()

	const source = `abstract interface class Port {
  Future<void> send(String id, CancelToken token);
}
class Mailer implements Port {
  Future<void> send(String id, CancelToken token) async {}
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/run.dart": source})
	var got []string
	for _, hit := range NewAnalyzer().Analyze(ctx) {
		if kind, ok := rootKind(hit); ok {
			got = append(got, kind+":"+strconv.Itoa(hit.Line))
		}
	}
	if want := []string{"position:5"}; !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
