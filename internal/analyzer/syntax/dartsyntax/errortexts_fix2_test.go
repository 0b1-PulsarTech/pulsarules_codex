package dartsyntax

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func dartFix2Cases() []dartErrorTextCase {
	return []dartErrorTextCase{
		{
			name: "declared variable assignment aliases inside catch",
			source: "void run() {\n" +
				"  try {\n" +
				"    work();\n" +
				"  } catch (e) {\n" +
				"    String msg;\n" +
				"    msg = e.toString();\n" +
				"    if (msg == 'x') {}\n" +
				"  }\n" +
				"}\n",
			want: []syntax.ErrorText{
				{Line: 7, Source: "e", Caught: true, Text: "x"},
			},
		},
		{
			name: "case call of same alias records a fact",
			source: "void run(dynamic error) {\n" +
				"  var m = error.message;\n" +
				"  m = m.toLowerCase();\n" +
				"  if (m == 'x') {}\n" +
				"}\n",
			want: []syntax.ErrorText{{Line: 4, Source: "error", Text: "x"}},
		},
	}
}
