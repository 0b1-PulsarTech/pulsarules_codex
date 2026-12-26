package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func tsErrorTexts(t *testing.T, text string) []syntax.ErrorText {
	t.Helper()
	return summarizeText(t, syntax.Source{Path: "src/a.ts"}, text).ErrorTexts
}

type scriptErrorTextCase struct {
	name string
	text string
	want []syntax.ErrorText
}

func scriptErrorTextCases() []scriptErrorTextCase {
	return slices.Concat([]scriptErrorTextCase{
		{
			name: "message equality",
			text: "function run(error: Error) {\n  if (error.message === \"not found\") {}\n}\n",
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "literal left, optional message and chain source",
			text: "function run(error: Error, result: any) {\n" +
				"  if (\"not found\" !== error?.message) {}\n" +
				"  if (result.error.message == \"missing\") {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "result.error", Text: "missing"},
			},
		},
		{
			name: "String and toString with trim and case",
			text: "function run(error: Error) {\n" +
				"  if (String(error) === \"not found\") {}\n" +
				"  if (error.toString() !== \"missing\") {}\n" +
				"  if (String(error).trim().toLowerCase() === \"gone\") {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "error", Text: "missing"},
				{Line: 4, Source: "error", Text: "gone"},
			},
		},
		{
			name: "includes startsWith and endsWith",
			text: "function run(error: Error) {\n" +
				"  if (error.message.includes(\"not found\")) {}\n" +
				"  if (error.message.startsWith(\"missing\")) {}\n" +
				"  if (error.message.endsWith(\"gone\")) {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "not found"},
				{Line: 3, Source: "error", Text: "missing"},
				{Line: 4, Source: "error", Text: "gone"},
			},
		},
		{
			name: "switch records one fact with the first literal case",
			text: "function run(error: Error) {\n" +
				"  switch (error.message) {\n" +
				"    case \"not found\":\n" +
				"      break;\n" +
				"    case \"missing\":\n" +
				"      break;\n" +
				"  }\n}\n",
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "local alias assigned once from a text form",
			text: "function run(error: Error) {\n" +
				"  const text = error.message;\n" +
				"  if (text === \"not found\") {}\n}\n",
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "local alias assigned twice is not a text form",
			text: "function run(error: Error) {\n" +
				"  let text = error.message;\n" +
				"  text = \"other\";\n" +
				"  if (text === \"not found\") {}\n}\n",
		},
		{
			name: "nested function sees outer alias",
			text: "function run(error: Error) {\n" +
				"  const text = error.message;\n" +
				"  const check = () => text === \"not found\";\n" +
				"  return check;\n}\n",
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "file const is known text",
			text: "const KIND = \"not found\";\n" +
				"function run(error: Error) {\n" +
				"  if (error.message === KIND) {}\n" +
				"  if (error.message.includes(KIND)) {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 3, Source: "error", Text: "not found"},
				{Line: 4, Source: "error", Text: "not found"},
			},
		},
		{
			name: "blank literal records its fact",
			text: "function run(error: Error) {\n  if (error.message === \"\") {}\n}\n",
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: ""}},
		},
		{
			name: "caught exception sets Caught",
			text: "function run() {\n" +
				"  try { work(); } catch (problem) {\n" +
				"    if (String(problem) === \"not found\") {}\n" +
				"  }\n}\n",
			want: []syntax.ErrorText{
				{Line: 3, Source: "problem", Caught: true, Text: "not found"},
			},
		},
		{
			name: "parameter and mutable local are not known text",
			text: "function run(error: Error, password: string) {\n" +
				"  let kind = \"not found\";\n" +
				"  if (error.message === password) {}\n" +
				"  if (error.message === kind) {}\n}\n",
		},
		{
			name: "competing text, regexp, replace and template record nothing",
			text: "function run(error: Error, other: any, password: string) {\n" +
				"  if (error.message === other.message) {}\n" +
				"  if (error.message.includes(password)) {}\n" +
				"  if (/x/.test(error.message)) {}\n" +
				"  error.message.replace(\"a\", \"b\");\n" +
				"  error.message.includes(`a${password}b`);\n" +
				"  error.message.startsWith(password);\n}\n",
		},
	}, scriptFix2Cases())
}

func TestCollectErrorTextsScript(t *testing.T) {
	t.Parallel()

	testCases := scriptErrorTextCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := tsErrorTexts(t, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
