package singleuse

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	const tsSource = `const once = 1;
const items = [1];
let count = 0;
let shared = 0;
export const publicName = 5;
const limit = 9;
function first() {
  const local = 2;
  return once + local + items.length + shared + limit;
}
const bump = () => count + count + shared;
class Thing {
  other = count;
  size() { return other.items; }
}
`
	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{name: "typescript", path: "src/a.ts", source: tsSource, want: []string{"once", "limit"}},
		{
			name: "javascript", path: "src/a.js",
			source: "const once = 1;\nfunction run() { return once; }\n",
			want:   []string{"once"},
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
