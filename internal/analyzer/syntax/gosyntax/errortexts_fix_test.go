package gosyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func goFixSource(body string) string {
	return "package acme\n\nimport (\n\t\"strings\"\n)\n\n" +
		"const packageKind = \"not found\"\nconst boom = \"missing\"\n\n" +
		"func run(err error, password string, other error, boom string) {\n" +
		body + "\n}\n"
}

func TestCollectErrorTextsGoFix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.ErrorText
	}{
		{
			name: "branch reassignment and sibling else if",
			body: "\tm := err.Error()\n" +
				"\tif m == \"404\" {\n" +
				"\t\tm = \"gone\"\n" +
				"\t} else if m == \"401\" {\n" +
				"\t\t_ = m\n" +
				"\t}",
			want: []syntax.ErrorText{
				{Line: 12, Source: "err", Text: "404"},
				{Line: 14, Source: "err", Text: "401"},
			},
		},
		{
			name: "assignment after test still aliases",
			body: "\tm := err.Error()\n" +
				"\t_ = m == \"not found\"\n" +
				"\tm = \"gone\"",
			want: []syntax.ErrorText{{Line: 12, Source: "err", Text: "not found"}},
		},
		{
			name: "last assignment literal before test is silent",
			body: "\tm := err.Error()\n" +
				"\tm = \"other\"\n" +
				"\t_ = m == \"not found\"",
		},
		{
			name: "inner block alias does not escape",
			body: "\tname := \"outer\"\n" +
				"\tif true {\n" +
				"\t\tname := err.Error()\n" +
				"\t\t_ = name == \"inner\"\n" +
				"\t}\n" +
				"\t_ = name == \"outer\"",
			want: []syntax.ErrorText{{Line: 14, Source: "err", Text: "inner"}},
		},
		{
			name: "inner function parameter hides outer alias",
			body: "\tmsg := err.Error()\n" +
				"\tfn := func(msg string) bool { return msg == \"not found\" }\n" +
				"\t_ = fn(\"\")",
		},
		{
			name: "loop variable hides outer alias",
			body: "\tmsg := err.Error()\n" +
				"\tfor _, msg := range []string{\"a\"} {\n" +
				"\t\t_ = msg == \"not found\"\n" +
				"\t}",
		},
		{
			name: "multiple assignment hides alias",
			body: "\tmsg := err.Error()\n" +
				"\tmsg, extra := \"a\", \"b\"\n" +
				"\t_ = msg == \"not found\"\n" +
				"\t_ = extra",
		},
		{
			name: "compound assignment hides alias",
			body: "\tmsg := err.Error()\n" +
				"\tmsg += \"!\"\n" +
				"\t_ = msg == \"not found\"",
		},
		{
			name: "known constant shadowed by parameter",
			body: "\t_ = strings.Contains(err.Error(), boom)",
		},
		{
			name: "known constant shadowed by local variable",
			body: "\tpackageKind := \"other\"\n" +
				"\t_ = err.Error() == packageKind",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := goFixSource(testCase.body)
			got := summarizeSource(t, source, plainSource(), "example.com/acme").ErrorTexts
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
