package pyfacts

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func pythonFix2Cases() []pythonErrorTextCase {
	return []pythonErrorTextCase{
		{
			name: "tuple assignment before text assignment aliases",
			lines: []string{
				"def run(e, code):",
				"    msg, code = \"\", 1",
				"    msg = str(e)",
				"    if msg == \"x\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 4, Source: "e", Text: "x"}},
		},
		{
			name: "case call of same alias records a fact",
			lines: []string{
				"def run(e):",
				"    m = str(e)",
				"    m = m.lower()",
				"    if m == \"x\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 4, Source: "e", Text: "x"}},
		},
		{
			name: "rebound caught name is not caught",
			lines: []string{
				"def run(other):",
				"    try:",
				"        work()",
				"    except ValueError as e:",
				"        e = other",
				"        if str(e) == \"x\":",
				"            pass",
			},
			want: []syntax.ErrorText{{Line: 6, Source: "e", Text: "x"}},
		},
		{
			name: "ternary with blank branch is a text form",
			lines: []string{
				"def run(e):",
				"    if (str(e) if e else \"\") == \"x\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "e", Text: "x"}},
		},
		{
			name: "ternary with None branch is a text form",
			lines: []string{
				"def run(e):",
				"    if (str(e) if e else None) == \"x\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "e", Text: "x"}},
		},
		{
			name: "mixed ternary conversion is not a conversion",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except ValueError as e:",
				"        m = e.cause.message if e.cause else str(e.cause)",
				"        if m == \"x\":",
				"            pass",
			},
			want: []syntax.ErrorText{
				{Line: 6, Source: "e.cause", Caught: true, Text: "x"},
			},
		},
	}
}
