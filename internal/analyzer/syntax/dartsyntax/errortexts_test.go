package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func dartErrorTexts(t *testing.T, source string) []syntax.ErrorText {
	t.Helper()
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	return file.ErrorTexts
}

type dartErrorTextCase struct {
	name   string
	source string
	want   []syntax.ErrorText
}

func dartErrorTextCases() []dartErrorTextCase {
	return slices.Concat([]dartErrorTextCase{
		{
			name:   "message equality",
			source: "void run(dynamic error) {\n  if (error.message == 'not found') {}\n}\n",
			want:   []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "literal left, optional message and chain source",
			source: "void run(dynamic error, dynamic result) {\n" +
				"  if ('not found' != error?.message) {}\n" +
				"  if (result.error.message == 'missing') {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "result.error", Text: "missing"},
			},
		},
		{
			name: "toString with case and trim",
			source: "void run(dynamic error) {\n" +
				"  if (error.toString() == 'not found') {}\n" +
				"  if (error.toString().toLowerCase().trim() == 'missing') {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "error", Text: "missing"},
			},
		},
		{
			name: "contains startsWith and endsWith",
			source: "void run(dynamic error) {\n" +
				"  if (error.message.contains('not found')) {}\n" +
				"  if (error.message.startsWith('missing')) {}\n" +
				"  if (error.message.endsWith('gone')) {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "error", Text: "missing"},
				{Line: 4, Source: "error", Text: "gone"},
			},
		},
		{
			name: "switch records one fact with the first literal case",
			source: "void run(dynamic error) {\n" +
				"  switch (error.message) {\n" +
				"    case 'not found':\n" +
				"      break;\n" +
				"    case 'missing':\n" +
				"      break;\n" +
				"  }\n}\n",
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "local alias assigned once from a text form",
			source: "void run(dynamic error) {\n" +
				"  final text = error.message;\n" +
				"  if (text == 'not found') {}\n}\n",
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "local alias assigned twice is not a text form",
			source: "void run(dynamic error) {\n" +
				"  var text = error.message;\n" +
				"  text = 'other';\n" +
				"  if (text == 'not found') {}\n}\n",
		},
		{
			name: "nested function sees outer alias",
			source: "void run(dynamic error) {\n" +
				"  final text = error.message;\n" +
				"  bool check() => text == 'not found';\n" +
				"  print(check());\n}\n",
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "file const is known text",
			source: "const kind = 'not found';\n" +
				"void run(dynamic error) {\n" +
				"  if (error.message == kind) {}\n" +
				"  if (error.message.contains(kind)) {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 3, Source: "error", Text: "not found"},
				{Line: 4, Source: "error", Text: "not found"},
			},
		},
		{
			name:   "blank literal records its fact",
			source: "void run(dynamic error) {\n  if (error.message == '') {}\n}\n",
			want:   []syntax.ErrorText{{Line: 2, Source: "error", Text: ""}},
		},
		{
			name: "caught exception sets Caught",
			source: "void run() {\n" +
				"  try {\n    work();\n  } catch (problem) {\n" +
				"    if (problem.toString() == 'not found') {}\n" +
				"  }\n}\n",
			want: []syntax.ErrorText{
				{Line: 5, Source: "problem", Caught: true, Text: "not found"},
			},
		},
		{
			name: "parameter and mutable local are not known text",
			source: "void run(dynamic error, String password) {\n" +
				"  final localKind = 'not found';\n" +
				"  if (error.message == password) {}\n" +
				"  if (error.message == localKind) {}\n}\n",
		},
		{
			name: "competing text, regexp, replaceAll and interpolation record nothing",
			source: "void run(dynamic error, dynamic other, String password) {\n" +
				"  if (error.message == other.message) {}\n" +
				"  if (error.message.contains(password)) {}\n" +
				"  if (RegExp('x').hasMatch(error.message)) {}\n" +
				"  error.message.replaceAll('a', 'b');\n" +
				"  error.message.contains('a${password}b');\n" +
				"  error.message.startsWith(password);\n}\n",
		},
	}, dartFix2Cases())
}

func TestCollectErrorTextsDart(t *testing.T) {
	t.Parallel()

	testCases := dartErrorTextCases()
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
