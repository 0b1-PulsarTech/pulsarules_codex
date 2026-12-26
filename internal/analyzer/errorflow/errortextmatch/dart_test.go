package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func dartSource(body string) string {
	return "void run(dynamic error, dynamic result, String password, dynamic other) {\n" +
		body + "\n}\n"
}

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []int
	}{
		{
			name: "message equality",
			body: "  if (error.message == 'not found') {}",
			want: []int{1},
		},
		{
			name: "optional, literal left, chain and toString",
			body: "  if ('missing' != error?.message) {}\n" +
				"  if (result.error.message == 'not found') {}\n" +
				"  if (error.toString() == 'gone') {}",
			want: []int{1, 2, 3},
		},
		{
			name: "contains, startsWith and endsWith",
			body: "  if (error.message.contains('missing')) {}\n" +
				"  if (error.message.startsWith('prefix')) {}\n" +
				"  if (error.message.endsWith('suffix')) {}",
			want: []int{1, 2, 3},
		},
		{
			name: "switch over message",
			body: "  switch (error.message) {\n" +
				"    case 'not found':\n      break;\n" +
				"    case 'missing':\n      break;\n  }",
			want: []int{1},
		},
		{
			name: "local alias",
			body: "  final text = error.message;\n  if (text == 'not found') {}",
			want: []int{2},
		},
		{
			name: "caught parameter is reported",
			body: "  try {\n    work();\n  } catch (problem) {\n" +
				"    if (problem.toString() == 'not found') {}\n  }",
			want: []int{4},
		},
		{
			name: "const known text",
			body: "  const kind = 'not found';\n  if (error.message == kind) {}",
			want: []int{2},
		},
		{
			name: "mirror, terror, event and reply are silent",
			body: "  if (mirror.message == 'not found') {}\n" +
				"  if (terror.message == 'not found') {}\n" +
				"  if (event == 'not found') {}\n" +
				"  if (reply.message == 'not found') {}",
		},
		{
			name: "password, blank, competing text and interpolation are silent",
			body: "  if (error.message == password) {}\n" +
				"  if (error.message == '') {}\n" +
				"  if (error.message == other.message) {}\n" +
				"  if (error.message.contains(password)) {}\n" +
				"  if (error.message.contains('a${password}b')) {}",
		},
		{
			name: "regexp and replaceAll are silent",
			body: "  if (RegExp('x').hasMatch(error.message)) {}\n" +
				"  error.message.replaceAll('a', 'b');",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, map[string]string{
				"lib/a.dart": dartSource(testCase.body),
			})
			hits := NewAnalyzer().Analyze(ctx)
			lines := make([]int, len(testCase.want))
			for idx, rel := range testCase.want {
				lines[idx] = 1 + rel
			}
			checkFindings(t, hits, "lib/a.dart", lines...)
		})
	}
}
