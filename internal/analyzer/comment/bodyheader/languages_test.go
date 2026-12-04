package bodyheader

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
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
			name: "typescript",
			path: "src/a.ts",
			source: "export function plain() {\n  // first\n  // second\n  return 1;\n}\n" +
				"export function fine() {\n  // one line\n  return 1;\n}\n" +
				"export const run = () => {\n  // first\n  // second\n  return 1;\n};\n" +
				"export function ok() {\n  const x = 1;\n  // after\n  // after two\n" +
				"  return x;\n}\n",
			want: []string{"src/a.ts:11", "src/a.ts:2"},
		},
		{
			name: "svelte",
			path: "src/A.svelte",
			source: "<script lang=\"ts\">\n  function plain() {\n    // first\n    // second\n" +
				"    return 1;\n  }\n</script>\n",
			want: []string{"src/A.svelte:3"},
		},
		{
			name: "python",
			path: "pkg/a.py",
			source: "def plain():\n    # first\n    # second\n    return 1\n" +
				"def fine():\n    # one line\n    return 1\n" +
				"def after():\n    x = 1\n    # a\n    # b\n    return x\n" +
				"def doc():\n    \"\"\"Doc.\"\"\"\n    # a\n    # b\n    return 1\n",
			want: []string{"pkg/a.py:2"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("spots = %v, want %v", got, testCase.want)
			}
		})
	}
}
