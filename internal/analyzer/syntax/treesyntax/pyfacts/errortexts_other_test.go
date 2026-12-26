package pyfacts

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func pythonOtherCases() []pythonErrorTextCase {
	return []pythonErrorTextCase{
		{
			name: "local alias assigned twice is not a text form",
			lines: []string{
				"def run(exc):",
				"    text = str(exc)",
				"    text = \"other\"",
				"    if text == \"not found\":",
				"        pass",
			},
		},
		{
			name: "nested function sees outer alias",
			lines: []string{
				"def run(exc):",
				"    text = str(exc)",
				"    def check():",
				"        return text == \"not found\"",
				"    return check",
			},
			want: []syntax.ErrorText{{Line: 4, Source: "exc", Text: "not found"}},
		},
		{
			name: "caught exception sets Caught",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as problem:",
				"        if str(problem) == \"not found\":",
				"            pass",
			},
			want: []syntax.ErrorText{
				{Line: 5, Source: "problem", Caught: true, Text: "not found"},
			},
		},
		{
			name: "module UPPER_CASE constant is known text",
			lines: []string{
				"NOT_FOUND = \"not found\"",
				"LOWER = \"ignored\"",
				"def run(exc):",
				"    if str(exc) == NOT_FOUND:",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 4, Source: "exc", Text: "not found"}},
		},
		{
			name: "ordinary variable is not known text",
			lines: []string{
				"kind = \"not found\"",
				"def run(exc):",
				"    if str(exc) == kind:",
				"        pass",
			},
		},
		{
			name: "parameter, interpolated string and competing text are not known",
			lines: []string{
				"def run(exc, password, other):",
				"    if str(exc) == password:",
				"        pass",
				"    if str(exc) == f\"not {password}\":",
				"        pass",
				"    if str(exc) == str(other):",
				"        pass",
			},
		},
		{
			name:  "blank literal records its fact",
			lines: []string{"def run(exc):", "    if str(exc) == \"\":", "        pass"},
			want:  []syntax.ErrorText{{Line: 2, Source: "exc", Text: ""}},
		},
		{
			name: "or chain gives two facts",
			lines: []string{
				"def run(exc):",
				"    if \"not found\" in str(exc) or \"missing\" in str(exc):",
				"        pass",
			},
			want: []syntax.ErrorText{
				{Line: 2, Source: "exc", Text: "not found"},
				{Line: 2, Source: "exc", Text: "missing"},
			},
		},
		{
			name: "out of scope replace and regexp record nothing",
			lines: []string{
				"import re",
				"def run(exc):",
				"    str(exc).replace(\"a\", \"b\")",
				"    if re.search(\"x\", str(exc)):",
				"        pass",
			},
		},
	}
}
