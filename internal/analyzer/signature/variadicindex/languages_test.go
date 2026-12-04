package variadicindex

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeRestLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "typescript rest indexed",
			path: "src/a.ts",
			source: "export function first(...names: string[]) {\n  return names[0];\n}\n" +
				"export function each(...names: string[]) {\n  return names.map((n) => n);\n}\n" +
				"export function other(...names: string[]) {\n  const rows = [1];\n" +
				"  return rows[0];\n}\n",
			want: []string{"src/a.ts:2"},
		},
		{
			name: "typescript closure and shadowing",
			path: "src/b.ts",
			source: "export const pick = (...args: number[]) => args[1];\n" +
				"export function outer(...args: number[]) {\n" +
				"  const inner = (args: number[]) => args[0];\n" +
				"  return inner;\n}\n" +
				"export function scoped(...args: number[]) {\n" +
				"  { const args = [1]; return args[0]; }\n}\n",
			want: []string{"src/b.ts:1"},
		},
		{
			name: "typescript read before the block redeclaration",
			path: "src/d.ts",
			source: "export function early(...args: number[]) {\n" +
				"  { const first = args[0];\n    const args = [first];\n    return args[0]; }\n}\n" +
				"export function caught(...args: number[]) {\n" +
				"  try { run(); } catch (args) { return args[0]; }\n}\n",
			want: []string{"src/d.ts:2"},
		},
		{
			name:   "javascript rest indexed",
			path:   "src/c.js",
			source: "function first(...names) {\n  return names[0];\n}\n",
			want:   []string{"src/c.js:2"},
		},
		{
			name: "python args indexed",
			path: "pkg/a.py",
			source: "def first(*args):\n    return args[0]\n" +
				"def each(*args):\n    return [item for item in args]\n" +
				"def other(*args):\n    rows = [1]\n    return rows[0]\n" +
				"def shadow(*args):\n    def inner(args):\n        return args[0]\n" +
				"    return inner\n" +
				"def comp(*args):\n    return [args[0] for args in rows]\n" +
				"def comp_outer(*args):\n    return [row for row in args[0]]\n" +
				"def comp_clash(*args):\n    return [row for args in args[0]]\n" +
				"def kw(**kwargs):\n    return kwargs['x']\n",
			want: []string{"pkg/a.py:15", "pkg/a.py:17", "pkg/a.py:2"},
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
