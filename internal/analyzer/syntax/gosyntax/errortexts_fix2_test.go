package gosyntax

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func goFix2Cases() []goErrorTextCase {
	const first = 14
	return []goErrorTextCase{
		{
			name: "switch init alias records one fact at the switch",
			body: "\tswitch msg := err.Error(); msg {\n" +
				"\tcase \"a\":\n" +
				"\t\t_ = 1\n" +
				"\t}",
			want: []syntax.ErrorText{{Line: first, Source: "err", Text: "a"}},
		},
		{
			name: "declared variable assignment aliases after declaration",
			body: "\tvar msg string\n" +
				"\tmsg = err.Error()\n" +
				"\tif msg == \"x\" {\n\t}",
			want: []syntax.ErrorText{{Line: first + 2, Source: "err", Text: "x"}},
		},
		{
			name: "case call of same alias records a fact",
			body: "\tm := err.Error()\n" +
				"\tm = strings.ToLower(m)\n" +
				"\t_ = m == \"x\"",
			want: []syntax.ErrorText{{Line: first + 2, Source: "err", Text: "x"}},
		},
	}
}
