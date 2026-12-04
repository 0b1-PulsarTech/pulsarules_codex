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
			name: "python", path: "app/state.py",
			source: "_ONCE = 1\n_ITEMS = [1]\n_count = 0\n_shared = 0\nPUBLIC = 5\n_LIMIT = 9\n" +
				"def first():\n    local = 2\n    return _ONCE + local + len(_ITEMS) + _shared + _LIMIT\n" +
				"def bump():\n    global _count\n    _count = _count + 1\n    return _shared\n",
			want: []string{"_ONCE", "_count", "_LIMIT"},
		},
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
