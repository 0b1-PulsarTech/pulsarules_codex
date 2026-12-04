package packagevar

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeScriptWording(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "typescript const over a mutable value", path: "src/a.ts",
			source: "const cache = new Map();\nlet total = 0;\n",
			want:   []string{"top-level const cache", "top-level var total"},
		},
		{
			name: "svelte rune module", path: "src/a.svelte.ts",
			source: "const rows = [1];\n",
			want:   []string{"top-level const rows"},
		},
		{
			name: "python screaming name over a mutable value", path: "app/state.py",
			source: "CACHE = {}\ncount = 0\n",
			want:   []string{"top-level constant CACHE", "top-level var count"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("messages = %q, want %q", got, testCase.want)
			}
		})
	}
}
