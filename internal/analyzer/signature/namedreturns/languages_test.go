package namedreturns

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeTupleLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "typescript tuples",
			path: "src/a.ts",
			source: "export function bounds(): [number, number] { return [1, 2]; }\n" +
				"export function named(): [low: number, high: number] { return [1, 2]; }\n" +
				"export function mixed(): [string, number] { return ['a', 1]; }\n" +
				"export function lazy(): Promise<[boolean, boolean]> { return x; }\n",
			want: []string{"src/a.ts:1", "src/a.ts:4"},
		},
		{
			name: "python tuples",
			path: "pkg/a.py",
			source: "def bounds() -> tuple[int, int]:\n    return 1, 2\n" +
				"def mixed() -> tuple[str, int]:\n    return 'a', 1\n" +
				"def spread() -> Tuple[int, str, int]:\n    return 1, 'a', 2\n" +
				"def seq() -> tuple[int, ...]:\n    return 1,\n",
			want: []string{"pkg/a.py:1", "pkg/a.py:5"},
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
