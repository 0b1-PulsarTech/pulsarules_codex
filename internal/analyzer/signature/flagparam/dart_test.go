package flagparam

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze_DartAbstractMethodDictatesNothing(t *testing.T) {
	t.Parallel()

	const source = `abstract interface class Port {
  void send(String id, bool urgent);
}
class Mailer {
  void send(String id, bool urgent) {
    if (urgent) print(id);
  }
}
void main() {
  Mailer().send('a', true);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
	if want := []string{"lib/a.dart:5"}; !slices.Equal(got, want) {
		t.Fatalf("spots = %v, want %v", got, want)
	}
}
