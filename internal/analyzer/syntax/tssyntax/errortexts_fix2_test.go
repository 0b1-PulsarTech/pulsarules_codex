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
	}
}
