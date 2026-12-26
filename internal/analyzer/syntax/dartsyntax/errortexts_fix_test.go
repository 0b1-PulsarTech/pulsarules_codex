package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type dartFixCase struct {
	name   string
	source string
	want   []syntax.ErrorText
}

func dartFixSource(body string) string {
	return "void run(dynamic error, dynamic result, String password, dynamic other, bool flag) {\n" +
		body + "\n}\n"
}

func dartFixCaughtAliasCases() []dartFixCase {
	return []dartFixCase{
		{
			name: "conversion code in catch is not caught",
			source: dartFixSource("  try { work(); } catch (e) {\n" +
				"    if (e.code.toString() == '404') {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e.code", Text: "404"}},
		},
		{
			name: "conversion of caught name sets Caught",
			source: dartFixSource("  try { work(); } catch (e) {\n" +
				"    if (e.toString() == 'not found') {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e", Caught: true, Text: "not found"}},
		},
		{
			name: "message chain in catch stays caught",
			source: dartFixSource("  try { work(); } catch (e) {\n" +
				"    if (e.code.message == '404') {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e.code", Caught: true, Text: "404"}},
		},
		{
			name: "stack trace parameter is not a caught name",
			source: dartFixSource("  try { work(); } catch (e, stack) {\n" +
				"    if (stack.toString() == 'x') {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "stack", Text: "x"}},
		},
		{
			name: "caught name hidden by closure parameter",
			source: dartFixSource("  try { work(); } catch (e) {\n" +
				"    final items = <String>[];\n" +
				"    items.map((e) => e.message == 'x');\n  }"),
			want: []syntax.ErrorText{{Line: 4, Source: "e", Text: "x"}},
		},
		{
			name: "branch reassignment and sibling else if",
			source: dartFixSource("  var m = error.message;\n" +
				"  if (m == '404') {\n" +
				"    m = 'gone';\n" +
				"  } else if (m == '401') {\n  }"),
			want: []syntax.ErrorText{
				{Line: 3, Source: "error", Text: "404"},
				{Line: 5, Source: "error", Text: "401"},
			},
		},
		{
			name: "assignment after test still aliases",
			source: dartFixSource("  var m = error.message;\n" +
				"  if (m == 'not found') {}\n  m = 'gone';"),
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "last assignment literal before test is silent",
			source: dartFixSource("  var m = error.message;\n" +
				"  m = 'x';\n  if (m == 'x') {}"),
		},
		{
			name: "two catches each own alias are both tested",
			source: dartFixSource("  try { work(); } catch (err) {\n" +
				"    final msg = err.message;\n" +
				"    if (msg == 'not found') {}\n  }\n" +
				"  try { work(); } catch (err) {\n" +
				"    final msg = err.message;\n" +
				"    if (msg == 'missing') {}\n  }"),
			want: []syntax.ErrorText{
				{Line: 4, Source: "err", Caught: true, Text: "not found"},
				{Line: 8, Source: "err", Caught: true, Text: "missing"},
			},
		},
		{
			name: "pattern assignment hides alias",
			source: dartFixSource("  var m = error.message;\n" +
				"  var rest = '';\n" +
				"  (m, rest) = ('x', 'y');\n" +
				"  if (m == 'x') {}"),
		},
		{
			name: "loop variable hides alias",
			source: dartFixSource("  var msg = error.message;\n" +
				"  for (final msg in <String>['a']) {\n    if (msg == 'x') {}\n  }"),
		},
		{
			name: "closure parameter hides outer alias",
			source: dartFixSource("  final msg = error.message;\n" +
				"  final inner = (String msg) => msg == 'x';\n" +
				"  inner('x');"),
		},
		{
			name: "closure default parameter hides outer alias",
			source: dartFixSource("  final msg = error.message;\n" +
				"  final inner = ([String msg = 'x']) => msg == 'x';\n" +
				"  inner();"),
		},
	}
}

func dartFixFormCases() []dartFixCase {
	return []dartFixCase{
		{
			name: "ternary branches of the same source are a text form",
			source: dartFixSource(
				"  if ((error is String ? error.message : error.toString()) == 'not found') {}",
			),
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "ternary branches of different sources are silent",
			source: dartFixSource(
				"  if ((flag ? error.message : other.toString()) == 'not found') {}",
			),
		},
		{
			name:   "nullish blank literal keeps the left source",
			source: dartFixSource("  if ((error.message ?? '') == 'not found') {}"),
			want:   []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name:   "or with same source text form keeps it",
			source: dartFixSource("  if ((error.message || error.toString()) == 'not found') {}"),
			want:   []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name:   "or with another source is silent",
			source: dartFixSource("  if ((error.message || other.toString()) == 'not found') {}"),
		},
		{
			name: "file constant shadowed by parameter is not known text",
			source: "const boom = 'not found';\n" +
				"void run(dynamic error, String boom) {\n" +
				"  if (error.message == boom) {}\n}\n",
		},
		{
			name: "file constant shadowed by local is not known text",
			source: "const boom = 'not found';\n" +
				"void run(dynamic error) {\n" +
				"  final boom = 'not found';\n" +
				"  if (error.message == boom) {}\n}\n",
		},
	}
}

func TestCollectErrorTextsDartFix(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(dartFixCaughtAliasCases(), dartFixFormCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := dartErrorTexts(t, testCase.source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
