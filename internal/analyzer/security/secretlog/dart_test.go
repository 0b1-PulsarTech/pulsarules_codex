package secretlog

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `void run(String token, int tokenCount, Creds creds) {
  print(token);
  print('count: $tokenCount');
  debugPrint('Bearer $token');
  log('signed in', error: creds.apiKey);
  _logger.info('user ' + userName);
  _logger.warning('refresh ' + refreshToken);
  logger.fine(password);
  print(token.length);
  stderr.writeln(secret);
  other.info(token);
}
`
	ctx := dartfixture.Context(t, map[string]string{
		"lib/src/a.dart":       source,
		"test/src/a_test.dart": "void main() { print(token); }\n",
	})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]int, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Line)
	}
	if want := []int{2, 4, 5, 7, 8, 10}; !slices.Equal(got, want) {
		t.Fatalf("lines = %v, want %v", got, want)
	}
}
