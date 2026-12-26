package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDartFix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []int
	}{
		{
			name: "caught code conversion is silent",
			source: "void run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (e.code.toString() == '404') {}\n" +
				"  }\n}\n",
		},
		{
			name: "caught direct conversion is reported",
			source: "void run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (e.toString() == 'not found') {}\n" +
				"  }\n}\n",
			want: []int{3},
		},
		{
			name: "caught message chain is reported",
			source: "void run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (e.status.message == '404') {}\n" +
				"  }\n}\n",
			want: []int{3},
		},
		{
			name: "stack trace parameter is silent",
			source: "void run() {\n" +
				"  try { work(); } catch (e, stack) {\n" +
				"    if (stack.toString() == 'x') {}\n" +
				"  }\n}\n",
		},
		{
			name: "caught name hidden by closure parameter is silent",
			source: "void run(dynamic items) {\n" +
				"  try { work(); } catch (e) {\n" +
				"    items.map((e) => e.message == 'x');\n" +
				"  }\n}\n",
		},
		{
			name: "branch reassignment reports both tests",
			source: "void run(dynamic error) {\n" +
				"  var m = error.message;\n" +
				"  if (m == '404') {\n" +
				"    m = 'gone';\n" +
				"  } else if (m == '401') {\n" +
				"  }\n}\n",
			want: []int{3, 5},
		},
		{
			name: "ternary of the same source is reported",
			source: "void run(dynamic error) {\n" +
				"  if ((error is String ? error.message : error.toString()) == 'not found') {}\n" +
				"}\n",
			want: []int{2},
		},
		{
			name: "nullish blank literal is reported",
			source: "void run(dynamic error) {\n" +
				"  if ((error.message ?? '') == 'not found') {}\n}\n",
			want: []int{2},
		},
		{
			name: "or same source is reported",
			source: "void run(dynamic error) {\n" +
				"  if ((error.message || error.toString()) == 'not found') {}\n}\n",
			want: []int{2},
		},
		{
			name: "or different source is silent",
			source: "void run(dynamic error, dynamic other) {\n" +
				"  if ((error.message || other.toString()) == 'not found') {}\n}\n",
		},
		{
			name: "std error names are silent",
			source: "void run(dynamic result) {\n" +
				"  if (result.stdErr.toString().contains('x')) {}\n" +
				"  if (result.std_err.toString().contains('x')) {}\n" +
				"  if (result.stderr.toString().contains('x')) {}\n" +
				"  if (result.pingErr.toString().contains('x')) {}\n" +
				"  if (result.runtime_error.toString().contains('x')) {}\n" +
				"}\n",
			want: []int{5, 6},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), "lib/a.dart", testCase.want...)
		})
	}
}
