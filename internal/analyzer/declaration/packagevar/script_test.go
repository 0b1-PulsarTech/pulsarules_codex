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
			want: []string{"count", "CACHE"},
		},
		{
			name: "python module loggers", path: "app/log.py",
			source: "logger = logging.getLogger(__name__)\nLOG = structlog.get_logger()\n" +
				"handler = logging.StreamHandler()\nclient = get_client()\n",
			want: []string{"handler", "client"},
		},
		{
			name: "python constant rebound through global", path: "app/state.py",
			source: "LIMIT = 3\nLABEL = 'x'\nlogger = logging.getLogger('a')\n" +
				"def grow():\n    global LIMIT, logger\n    LIMIT = 4\n    logger = None\n",
			want: []string{"LIMIT", "logger"},
		},
		{
			name: "typescript module loggers", path: "src/log.ts",
			source: "const logger = pino({ level: 'info' });\nconst log = createLogger('a');\n" +
				"const other = log4js.getLogger();\nlet current = createLogger('b');\n" +
				"const cache = createCache();\n",
			want: []string{"current", "cache"},
		},
		{
			name: "svelte module script holds module state", path: "src/A.svelte",
			source: "<script module lang=\"ts\">\n  let shared = 0;\n  const cache = new Map();\n" +
				"  const limit = 3;\n</script>\n<script lang=\"ts\">\n  let count = 0;\n</script>\n",
			want: []string{"shared", "cache"},
		},
		{
			name: "svelte legacy context module script", path: "src/B.svelte",
			source: "<script context=\"module\">\n  export let total = 0;\n</script>\n",
			want:   []string{"total"},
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
