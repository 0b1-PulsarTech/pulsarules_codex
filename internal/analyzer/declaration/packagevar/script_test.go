package packagevar

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "typescript", path: "src/a.ts",
			source: "const limit = 3;\nlet total = 0;\nconst cache = new Map();\n" +
				"const items = [1];\nexport const label = 'x';\nconst frozen = ['a'] as const;\n" +
				"export let shared = 0;\nconst run = () => limit;\n",
			want: []string{"total", "cache", "items", "shared"},
		},
		{
			name: "javascript", path: "src/a.js",
			source: "const limit = 3;\nvar total = 0;\nconst table = {};\n",
			want:   []string{"total", "table"},
		},
		{
			name: "python", path: "app/state.py",
			source: "LIMIT = 3\ncount = 0\nCACHE = {}\nROWS = ('a',)\n__all__ = ['count']\n" +
				"T = TypeVar('T')\nlogger = getLogger('x')\n",
			want: []string{"count", "CACHE", "logger"},
		},
		{
			name: "svelte component state is not module state", path: "src/A.svelte",
			source: "<script>\n  let count = 0;\n  const items = [];\n</script>\n",
		},
		{
			name: "sveltekit route exports are read by the framework", path: "src/routes/+page.ts",
			source: "export const prerender = true;\nexport const actions = { save: 1 };\n" +
				"let shared = 0;\n",
			want: []string{"shared"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, hit.Symbol)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("symbols = %q, want %q", got, testCase.want)
			}
		})
	}
}
