package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type pythonFixCase struct {
	name  string
	lines []string
	want  []syntax.ErrorText
}

func pythonFixAliasCases() []pythonFixCase {
	return []pythonFixCase{
		{
			name: "branch reassignment gives two facts",
			lines: []string{
				"def run(exc):",
				"    m = str(exc)",
				"    if \"404\" in m:",
				"        m = \"gone\"",
				"    elif \"401\" in m:",
				"        m = \"denied\"",
			},
			want: []syntax.ErrorText{
				{Line: 3, Source: "exc", Text: "404"},
				{Line: 5, Source: "exc", Text: "401"},
			},
		},
		{
			name: "assignment after test still aliases",
			lines: []string{
				"def run(exc):",
				"    m = str(exc)",
				"    if m == \"404\":",
				"        pass",
				"    m = \"gone\"",
			},
			want: []syntax.ErrorText{{Line: 3, Source: "exc", Text: "404"}},
		},
		{
			name: "last assignment literal before test is silent",
			lines: []string{
				"def run(exc):",
				"    m = str(exc)",
				"    m = \"x\"",
				"    if m == \"x\":",
				"        pass",
			},
		},
		{
			name: "tuple assignment hides alias",
			lines: []string{
				"def run(exc):",
				"    msg = str(exc)",
				"    msg, rest = split()",
				"    if msg == \"not found\":",
				"        pass",
			},
		},
		{
			name: "compound assignment hides alias",
			lines: []string{
				"def run(exc):",
				"    msg = str(exc)",
				"    msg += \"!\"",
				"    if msg == \"not found\":",
				"        pass",
			},
		},
		{
			name: "loop variable hides alias",
			lines: []string{
				"def run(exc):",
				"    msg = str(exc)",
				"    for msg in lines:",
				"        if msg == \"not found\":",
				"            pass",
			},
		},
		{
			name: "inner function parameter hides outer alias",
			lines: []string{
				"def run(exc):",
				"    msg = str(exc)",
				"    def inner(msg):",
				"        return msg == \"not found\"",
				"    return inner",
			},
		},
		{
			name: "ternary of the same source is a text form",
			lines: []string{
				"def run(exc):",
				"    if (exc.message if hasattr(exc, \"message\") else str(exc)) == \"not found\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 2, Source: "exc", Text: "not found"}},
		},
		{
			name: "ternary of different sources is silent",
			lines: []string{
				"def run(exc, other, flag):",
				"    if (exc.message if flag else str(other)) == \"not found\":",
				"        pass",
			},
		},
		{
			name: "ternary with a non text branch is silent",
			lines: []string{
				"def run(exc, flag, fallback):",
				"    if (exc.message if flag else fallback) == \"not found\":",
				"        pass",
			},
		},
		{
			name: "alias of ternary resolves to its source",
			lines: []string{
				"def run(exc, flag):",
				"    m = exc.message if flag else str(exc)",
				"    if m == \"not found\":",
				"        pass",
			},
			want: []syntax.ErrorText{{Line: 3, Source: "exc", Text: "not found"}},
		},
	}
}

func pythonFixCases() []pythonFixCase {
	return slices.Concat(pythonFixCaughtCases(), pythonFixAliasCases())
}

func TestCollectErrorTextsPythonFix(t *testing.T) {
	t.Parallel()

	testCases := pythonFixCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).ErrorTexts
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
