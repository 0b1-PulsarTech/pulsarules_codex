package pyfacts

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func pythonTextFormCases() []pythonErrorTextCase {
	return []pythonErrorTextCase{
		{
			name:  "str equality",
			lines: []string{"def run(exc):", "    if str(exc) == \"not found\":", "        pass"},
			want:  []syntax.ErrorText{{Line: 2, Source: "exc", Text: "not found"}},
		},
		{
			name:  "message inequality with literal on the left",
			lines: []string{"def run(exc):", "    if \"missing\" != exc.message:", "        pass"},
			want:  []syntax.ErrorText{{Line: 2, Source: "exc", Text: "missing"}},
		},
		{
			name: "args subscript and case call",
			lines: []string{
				"def run(exc):",
				"    if exc.args[0].upper() == \"missing\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "exc", Text: "missing"}},
		},
		{
			name: "chain source",
			lines: []string{
				"def run(result):",
				"    if result.error.message == \"not found\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "result.error", Text: "not found"}},
		},
		{
			name: "case and trim calls are looked through",
			lines: []string{
				"def run(exc):",
				"    if str(exc).strip().lower() == \"not found\":",
				"        pass",
				"    if exc.message.casefold().upper() == \"gone\":",
				"        pass",
			},
			want: []syntax.ErrorText{
				{Line: 2, Source: "exc", Text: "not found"},
				{Line: 4, Source: "exc", Text: "gone"},
			},
		},
		{
			name: "startswith and endswith with a tuple first literal",
			lines: []string{
				"def run(exc):",
				"    if str(exc).startswith(\"not found\"):",
				"        pass",
				"    if exc.message.endswith((\"missing\", \"gone\")):",
				"        pass",
			},
			want: []syntax.ErrorText{
				{Line: 2, Source: "exc", Text: "not found"},
				{Line: 4, Source: "exc", Text: "missing"},
			},
		},
		{
			name: "membership in and not in",
			lines: []string{
				"def run(exc):",
				"    if \"not found\" in str(exc):",
				"        pass",
				"    if \"missing\" not in exc.message:",
				"        pass",
			},
			want: []syntax.ErrorText{
				{Line: 2, Source: "exc", Text: "not found"},
				{Line: 4, Source: "exc", Text: "missing"},
			},
		},
		{
			name: "match records one fact with the first literal case",
			lines: []string{
				"def run(exc):",
				"    match str(exc):",
				"        case _:",
				"            pass",
				"        case \"not found\":",
				"            pass",
				"        case \"missing\":",
				"            pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "exc", Text: "not found"}},
		},
		{
			name: "local alias assigned once from a text form",
			lines: []string{
				"def run(exc):",
				"    text = str(exc).lower()",
				"    if text == \"not found\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 3, Source: "exc", Text: "not found"}},
		},
	}
}
