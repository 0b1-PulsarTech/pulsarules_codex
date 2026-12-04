package identifier

import (
	"slices"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

type scriptCase struct {
	name   string
	path   string
	source string
	want   []string
}

func runScriptCases(t *testing.T, testCases []scriptCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			hits := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(hits))
			for _, hit := range hits {
				got = append(got, strconv.Itoa(hit.Line)+" "+hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("messages\n got %q\nwant %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name: "typescript",
			path: "src/a.ts",
			source: "const retry1 = 0;\nconst retry2 = 0;\nconst sha256 = 0;\nconst strName = \"\";\n" +
				"const manager: Manager = load();\nfunction fetchAll(data: number) {\n" +
				"  const info = 1;\n  const user = data + info;\n  return user;\n}\n" +
				"class Scale {\n  tally(iCount: number) { return iCount; }\n}\n" +
				"const sizes = [1].map((strItem) => strItem);\n" +
				"function build(manager: Manager) { return manager; }\n",
			want: []string{
				`1 numbered name "retry1" suggests sequential naming`,
				`2 numbered name "retry2" suggests sequential naming`,
				`4 name "strName" appears to use Hungarian notation`,
				`6 name "data" contains a noise word`,
				`7 name "info" contains a noise word`,
				`12 name "iCount" appears to use Hungarian notation`,
			},
		},
		{
			name: "javascript", path: "src/a.js",
			source: "let retry1 = 0;\nlet retry2 = 0;\nfunction run(data) { return data; }\n",
			want: []string{
				`1 numbered name "retry1" suggests sequential naming`,
				`2 numbered name "retry2" suggests sequential naming`,
				`3 name "data" contains a noise word`,
			},
		},
		{
			name: "python", path: "app/run.py",
			source: "retry1 = 0\nretry2 = 0\nstrName = ''\nmanager: Manager = load()\n" +
				"def fetch(data, manager: Manager):\n    info = 1\n    return data + info\n" +
				"class Scale:\n    mountain1 = 1\n    mountain2 = 2\n    def tally(self, iCount):\n" +
				"        return iCount\n",
			want: []string{
				`1 numbered name "retry1" suggests sequential naming`,
				`2 numbered name "retry2" suggests sequential naming`,
				`3 name "strName" appears to use Hungarian notation`,
				`5 name "data" contains a noise word`,
				`6 name "info" contains a noise word`,
				`11 name "iCount" appears to use Hungarian notation`,
			},
		},
	})
}

func TestAnalyzeSvelteComponents(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name:   "sveltekit route components receive data from the framework",
			path:   "src/routes/+page.svelte",
			source: "<script lang=\"ts\">\n  let { data } = $props();\n</script>\n",
		},
		{
			name: "data is noise in other components", path: "src/lib/Card.svelte",
			source: "<script lang=\"ts\">\n  let { data } = $props();\n</script>\n",
			want:   []string{`2 name "data" contains a noise word`},
		},
		{
			name:   "svelte",
			path:   "src/Page.svelte",
			source: "<script lang=\"ts\">\n  let retry1 = 0;\n  let retry2 = 0;\n</script>\n<p>hi</p>\n",
			want: []string{
				`2 numbered name "retry1" suggests sequential naming`,
				`3 numbered name "retry2" suggests sequential naming`,
			},
		},
	})
}
