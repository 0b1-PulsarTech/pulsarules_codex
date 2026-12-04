package identifier

import (
	"slices"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	const tsSource = `const retry1 = 0;
const retry2 = 0;
const sha256 = 0;
const strName = "";
const manager: Manager = load();
function fetchAll(data: number) {
  const info = 1;
  const user = data + info;
  return user;
}
class Scale {
  tally(iCount: number) { return iCount; }
}
const sizes = [1].map((strItem) => strItem);
function build(manager: Manager) { return manager; }
`
	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "typescript", path: "src/a.ts", source: tsSource,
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
		{
			name: "svelte", path: "src/Page.svelte",
			source: "<script lang=\"ts\">\n  let retry1 = 0;\n  let retry2 = 0;\n</script>\n<p>hi</p>\n",
			want: []string{
				`2 numbered name "retry1" suggests sequential naming`,
				`3 numbered name "retry2" suggests sequential naming`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, strconv.Itoa(hit.Line)+" "+hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("messages\n got %q\nwant %q", got, testCase.want)
			}
		})
	}
}
