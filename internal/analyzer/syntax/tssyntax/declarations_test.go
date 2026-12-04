package tssyntax

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_Declarations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		text string
		want []string
	}{
		{
			name: "typescript module state", path: "src/a.ts",
			text: "const limit = 3;\nlet total = 0;\nexport const made = new Box();\n",
			want: []string{"limit", "total", "made"},
		},
		{
			name: "javascript module state", path: "src/a.js",
			text: "const limit = 3;\nvar total = 0;\n",
			want: []string{"limit", "total"},
		},
		{
			name: "a test module runs top to bottom as a script", path: "src/a.test.ts",
			text: "const app = boot();\nlet total = 0;\ntest('x', () => app);\n",
		},
		{
			name: "svelte instance script holds component state, not module state",
			path: "src/A.svelte",
			text: "<script lang=\"ts\">\n  let count = 0;\n  const limit = 3;\n</script>\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := syntax.Source{
				Path: testCase.path, IsTest: strings.Contains(testCase.path, ".test."),
			}
			got := summarizeText(t, source, testCase.text)
			var names []string
			for _, decl := range got.Declarations {
				names = append(names, decl.Name)
			}
			if len(names) != len(testCase.want) {
				t.Fatalf("declarations = %q, want %q", names, testCase.want)
			}
			for idx, want := range testCase.want {
				if names[idx] != want {
					t.Fatalf("declarations = %q, want %q", names, testCase.want)
				}
			}
		})
	}
}
