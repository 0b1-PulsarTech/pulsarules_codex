package gitinitbranch

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `void main() {
  Process.runSync('git', ['init']);
  Process.runSync('git', ['checkout', 'main']);
}
void named() {
  Process.runSync('git', ['init', '-b', 'main']);
  Process.runSync('git', ['checkout', 'main']);
}
void bare() {
  Process.runSync('git', ['init', '--bare']);
  Process.runSync('git', ['checkout', 'main']);
}
`
	ctx := dartfixture.Context(t, map[string]string{
		"test/repo_test.dart": source,
		"lib/src/repo.dart":   source,
	})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.File+":"+string(rune('0'+hit.Line)))
	}
	if want := []string{"test/repo_test.dart:2"}; !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
