package emptywrap

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript constructions",
			files: map[string]string{
				"src/a.ts": "export function run(e: Error) {\n" +
					"  const a = new AppError('', { cause: e });\n" +
					"  const b = new Error(' ', { cause: e });\n" +
					"  const c = new AppError({ cause: e });\n" +
					"  const d = new AppError('load thing', { cause: e });\n" +
					"  const f = new AppError('', { cause: e, code: 1 });\n" +
					"  const g = new AppError('');\n" +
					"  const h = new AppError(e);\n" +
					"  return [a, b, c, d, f, g, h];\n" +
					"}\n",
				"src/a.test.ts": "test('x', () => { new AppError('', { cause: e }); });\n",
			},
			want: []string{"src/a.ts:2", "src/a.ts:3", "src/a.ts:4"},
		},
		{
			name: "svelte script construction",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  const err = new AppError('', { cause: e });\n</script>\n",
			},
			want: []string{"src/A.svelte:2"},
		},
		{
			name: "python calls and raise from",
			files: map[string]string{
				"app/a.py": "def run(e):\n" +
					"    a = AppError('', cause=e)\n" +
					"    b = AppError(cause=e)\n" +
					"    c = AppError('load thing', cause=e)\n" +
					"    d = AppError('')\n" +
					"    raise AppError() from e\n" +
					"\n" +
					"def two(e):\n" +
					"    raise AppError('  ') from e\n" +
					"\n" +
					"def three(e):\n" +
					"    raise AppError from e\n" +
					"\n" +
					"def four(e, y):\n" +
					"    raise AppError('load thing') from e\n" +
					"\n" +
					"def five(e, y):\n" +
					"    raise AppError(f'load {y}') from e\n" +
					"\n" +
					"def six(e):\n" +
					"    raise AppError()\n",
				"tests/test_a.py": "def test_x(e):\n    raise AppError() from e\n",
			},
			want: []string{"app/a.py:12", "app/a.py:2", "app/a.py:3", "app/a.py:6", "app/a.py:9"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()

	const source = "DomainError run(Object e) {\n" +
		"  final a = AppError(cause: e);\n" +
		"  final b = AppError('', cause: e);\n" +
		"  final c = Unavailable('load thing', cause: e);\n" +
		"  final d = AppError('');\n" +
		"  final f = AppError('', cause: e, code: 1);\n" +
		"  return a;\n" +
		"}\n"
	ctx := dartfixture.Context(t, map[string]string{
		"lib/src/a.dart":       source,
		"test/src/a_test.dart": source,
	})
	got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
	if want := []string{"lib/src/a.dart:2", "lib/src/a.dart:3"}; !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
