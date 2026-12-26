package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type scriptFixCase struct {
	name string
	text string
	want []syntax.ErrorText
}

func scriptFixSource(body string) string {
	return "function run(error: Error, result: any, password: string, other: any, flag: boolean, items: string[]) {\n" +
		body + "\n}\n"
}

func scriptFixCaughtAliasCases() []scriptFixCase {
	return []scriptFixCase{
		{
			name: "conversion code in catch is not caught",
			text: scriptFixSource("  try { work(); } catch (e) {\n" +
				"    if (String(e.code) === \"23505\") {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e.code", Text: "23505"}},
		},
		{
			name: "conversion of caught name sets Caught",
			text: scriptFixSource("  try { work(); } catch (e) {\n" +
				"    if (String(e) === \"not found\") {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e", Caught: true, Text: "not found"}},
		},
		{
			name: "toString of dotted source is not caught",
			text: scriptFixSource("  try { work(); } catch (e) {\n" +
				"    if (e.status.toString() === \"404\") {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e.status", Text: "404"}},
		},
		{
			name: "message chain in catch stays caught",
			text: scriptFixSource("  try { work(); } catch (e) {\n" +
				"    if (e.status.message === \"404\") {}\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e.status", Caught: true, Text: "404"}},
		},
		{
			name: "caught name hidden by arrow parameter",
			text: scriptFixSource("  try { work(); } catch (e) {\n" +
				"    items.find((e) => e.message === \"x\");\n  }"),
			want: []syntax.ErrorText{{Line: 3, Source: "e", Text: "x"}},
		},
		{
			name: "branch reassignment and sibling else if",
			text: scriptFixSource("  let m = error.message;\n" +
				"  if (m === \"404\") {\n" +
				"    m = \"gone\";\n" +
				"  } else if (m === \"401\") {\n  }"),
			want: []syntax.ErrorText{
				{Line: 3, Source: "error", Text: "404"},
				{Line: 5, Source: "error", Text: "401"},
			},
		},
		{
			name: "assignment after test still aliases",
			text: scriptFixSource("  let m = error.message;\n" +
				"  if (m === \"not found\") {}\n  m = \"gone\";"),
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "last assignment literal before test is silent",
			text: scriptFixSource("  let m = error.message;\n" +
				"  m = \"x\";\n  if (m === \"x\") {}"),
		},
		{
			name: "two catches each own alias are both tested",
			text: scriptFixSource("  try { work(); } catch (err) {\n" +
				"    const msg = err.message;\n" +
				"    if (msg === \"not found\") {}\n  }\n" +
				"  try { work(); } catch (err) {\n" +
				"    const msg = err.message;\n" +
				"    if (msg === \"missing\") {}\n  }"),
			want: []syntax.ErrorText{
				{Line: 4, Source: "err", Caught: true, Text: "not found"},
				{Line: 8, Source: "err", Caught: true, Text: "missing"},
			},
		},
		{
			name: "destructuring assignment hides alias",
			text: scriptFixSource("  let m = error.message;\n" +
				"  [m] = [\"x\"];\n  if (m === \"x\") {}"),
		},
		{
			name: "loop variable hides alias",
			text: scriptFixSource("  const msg = error.message;\n" +
				"  for (const msg of items) {\n    if (msg === \"x\") {}\n  }"),
		},
		{
			name: "arrow parameter hides outer alias",
			text: scriptFixSource("  const msg = error.message;\n" +
				"  items.find((msg) => msg === \"x\");"),
		},
		{
			name: "parameter with default hides outer alias",
			text: scriptFixSource("  const msg = error.message;\n" +
				"  function inner(msg = \"x\") {\n    if (msg === \"x\") {}\n  }"),
		},
	}
}

func scriptFixFormCases() []scriptFixCase {
	return []scriptFixCase{
		{
			name: "ternary branches of the same source are a text form",
			text: scriptFixSource(
				"  if ((error instanceof Error ? error.message : String(error)) === \"not found\") {}",
			),
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "ternary branches of different sources are silent",
			text: scriptFixSource(
				"  if ((flag ? error.message : String(other)) === \"not found\") {}",
			),
		},
		{
			name: "ternary with a non text branch is silent",
			text: scriptFixSource("  if ((flag ? error.message : other) === \"not found\") {}"),
		},
		{
			name: "alias of ternary resolves to its source",
			text: scriptFixSource("  const message = flag ? error.message : String(error);\n" +
				"  if (message.includes(\"not found\")) {}"),
			want: []syntax.ErrorText{{Line: 3, Source: "error", Text: "not found"}},
		},
		{
			name: "nullish blank literal keeps the left source",
			text: scriptFixSource("  if ((error.message ?? \"\") === \"not found\") {}"),
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "or with same source text form keeps it",
			text: scriptFixSource("  if ((error.message || String(error)) === \"not found\") {}"),
			want: []syntax.ErrorText{{Line: 2, Source: "error", Text: "not found"}},
		},
		{
			name: "or with another source is silent",
			text: scriptFixSource("  if ((error.message || String(other)) === \"not found\") {}"),
		},
		{
			name: "file constant shadowed by parameter is not known text",
			text: "const boom = \"not found\";\n" +
				"function run(error: Error, boom: string) {\n" +
				"  if (error.message === boom) {}\n}\n",
		},
		{
			name: "file constant shadowed by local is not known text",
			text: "const boom = \"not found\";\n" +
				"function run(error: Error) {\n" +
				"  let boom = \"not found\";\n" +
				"  if (error.message === boom) {}\n}\n",
		},
	}
}

func TestCollectErrorTextsScriptFix(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(scriptFixCaughtAliasCases(), scriptFixFormCases())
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
