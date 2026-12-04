package fieldchain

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
			source: "export const same = (a: P, b: P) =>\n" +
				"  a.id === b.id && a.name === b.name && a.age === b.age;\n" +
				"export const two = (a: P, b: P) => a.id === b.id && a.name === b.name;\n" +
				"export const diff = (a: P, b: P) =>\n" +
				"  a.id !== b.id || a.name !== b.name || a.age !== b.age;\n" +
				"export const mixed = (a: P, b: P) =>\n" +
				"  a.id === b.id || a.name === b.name || a.age === b.age;\n" +
				"export const zero = (a: P) => a.x === 0 && a.y === null && a.z === undefined;\n" +
				"export const whole = (a: P, b: P) => a.id === b.id && a.name === b.name && a === b;\n",
			want: []string{"src/a.ts:2", "src/a.ts:5"},
		},
		{
			name: "python",
			path: "pkg/a.py",
			source: "def same(a, b):\n    return a.id == b.id and a.name == b.name and a.age == b.age\n" +
				"def two(a, b):\n    return a.id == b.id and a.name == b.name\n" +
				"def diff(a, b):\n    return a.id != b.id or a.name != b.name or a.age != b.age\n" +
				"def mixed(a, b):\n    return a.id == b.id or a.name == b.name or a.age == b.age\n" +
				"def zero(a):\n    return a.x == 0 and a.y is None and a.z == ''\n",
			want: []string{"pkg/a.py:2", "pkg/a.py:6"},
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
