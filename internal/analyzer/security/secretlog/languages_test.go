package secretlog

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript console and logger calls",
			files: map[string]string{
				"src/a.ts": "export function run(token: string, tokenCount: number, creds: Creds) {\n" +
					"  console.log(token);\n" +
					"  console.log(`count ${tokenCount}`);\n" +
					"  console.error('Bearer ' + token);\n" +
					"  logger.info(creds.apiKey);\n" +
					"  this.log.warn(password);\n" +
					"  console.log(token.length);\n" +
					"  other.info(token);\n" +
					"}\n",
				"src/a.test.ts": "test('x', () => { console.log(token); });\n",
			},
			want: []string{"src/a.ts:2", "src/a.ts:4", "src/a.ts:5", "src/a.ts:6"},
		},
		{
			name: "svelte script console call",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  let secret = 'x';\n  console.debug(secret);\n</script>\n",
			},
			want: []string{"src/A.svelte:3"},
		},
		{
			name: "python print logging and logger calls",
			files: map[string]string{
				"app/a.py": "import logging\n\nlog = logging.getLogger(__name__)\n\n" +
					"def run(token, token_count, creds):\n" +
					"    print(token)\n" +
					"    print(f'count {token_count}')\n" +
					"    logging.info('Bearer %s', token)\n" +
					"    log.warning(creds.api_key)\n" +
					"    self.logger.error(password)\n" +
					"    other.info(token)\n",
				"tests/test_a.py": "def test_x():\n    print(token)\n",
			},
			want: []string{"app/a.py:10", "app/a.py:6", "app/a.py:8", "app/a.py:9"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
