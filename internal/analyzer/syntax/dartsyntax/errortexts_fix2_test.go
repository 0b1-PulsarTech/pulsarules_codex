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
		{
			name: "ternary with blank branch is a text form",
			source: "void run(dynamic e) {\n" +
				"  if ((e is String ? e.message : '') == 'x') {}\n" +
				"}\n",
			want: []syntax.ErrorText{{Line: 2, Source: "e", Text: "x"}},
		},
		{
			name: "mixed ternary conversion is not a conversion",
			source: "void run() {\n" +
				"  try {\n" +
				"    work();\n" +
				"  } catch (e) {\n" +
				"    final m = e.cause is String ? " +
				"e.cause.message : e.cause.toString();\n" +
				"    if (m == 'x') {}\n" +
				"  }\n" +
				"}\n",
			want: []syntax.ErrorText{
				{Line: 6, Source: "e.cause", Caught: true, Text: "x"},
			},
		},
	}
}
