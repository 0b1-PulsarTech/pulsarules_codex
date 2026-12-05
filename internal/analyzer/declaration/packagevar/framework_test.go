package packagevar

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeFrameworkExports(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "sveltekit hooks export is read by the framework", path: "src/hooks.ts",
			source: "export const transport = { catalog: {} };\nlet shared = 0;\n",
			want:   []string{"shared"},
		},
		{
			name: "sveltekit hooks private state stays flagged", path: "src/hooks.ts",
			source: "const decoded = {};\nexport const transport = { catalog: {} };\n",
			want:   []string{"decoded"},
		},
		{
			name: "a hooks name outside the framework file stays flagged", path: "src/lib/hooks.ts",
			source: "export const transport = { catalog: {} };\n",
			want:   []string{"transport"},
		},
		{
			name: "svelte module script exports a context key", path: "src/A.svelte",
			source: "<script module lang=\"ts\">\n  export const key = Symbol('k');\n" +
				"  const cache = new Map();\n</script>\n",
			want: []string{"cache"},
		},
		{
			name: "a symbol outside a svelte module stays flagged", path: "src/a.ts",
			source: "export const key = Symbol('k');\n",
			want:   []string{"key"},
		},
		{
			name: "a lone rune signal in a svelte module", path: "src/lib/hydrated.svelte.ts",
			source: "export const hydration = $state({ done: false });\n",
		},
		{
			name: "two rune states in a svelte module stay flagged", path: "src/lib/two.svelte.ts",
			source: "export const first = $state({ done: false });\n" +
				"export const second = $state([]);\n",
			want: []string{"first", "second"},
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
