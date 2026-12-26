package tssyntax

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func scriptFix2Cases() []scriptErrorTextCase {
	return []scriptErrorTextCase{
		{
			name: "declared variable assignment aliases after declaration",
			text: "function run(error: Error) {\n" +
				"  let msg: string;\n" +
				"  msg = error.message;\n" +
				"  if (msg === 'x') {}\n}\n",
			want: []syntax.ErrorText{{Line: 4, Source: "error", Text: "x"}},
		},
		{
			name: "case call of same alias records a fact",
			text: "function run(error: Error) {\n" +
				"  let m = error.message;\n" +
				"  m = m.toLowerCase();\n" +
				"  if (m === 'x') {}\n}\n",
			want: []syntax.ErrorText{{Line: 4, Source: "error", Text: "x"}},
		},
		{
			name: "ternary with blank null or undefined branch is a text form",
			text: "function run(error: Error) {\n" +
				"  if ((error instanceof Error ? error.message : '') === 'x') {}\n" +
				"  if ((error instanceof Error ? error.message : null) === 'x') {}\n" +
				"  if ((error instanceof Error ? error.message : undefined) === 'x') {}\n}\n",
			want: []syntax.ErrorText{
				{Line: 2, Source: "error", Text: "x"},
				{Line: 3, Source: "error", Text: "x"},
				{Line: 4, Source: "error", Text: "x"},
			},
		},
		{
			name: "ternary with non blank literal branch is not a text form",
			text: "function run(error: Error) {\n" +
				"  if ((error instanceof Error ? error.message : 'unknown') === 'x') {}\n}\n",
		},
		{
			name: "mixed ternary conversion is not a conversion",
			text: "function run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    const m = e.cause instanceof Error ? " +
				"e.cause.message : String(e.cause);\n" +
				"    if (m === 'x') {}\n" +
				"  }\n}\n",
			want: []syntax.ErrorText{
				{Line: 4, Source: "e.cause", Caught: true, Text: "x"},
			},
		},
	}
}
