package gosyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func goErrorTextSource(body string) string {
	return "package acme\n\nimport (\n\t\"errors\"\n\t\"regexp\"\n\t\"strings\"\n)\n\n" +
		"const packageKind = \"not found\"\n\n" +
		"type outcome struct{ error error }\n\n" +
		"func run(err error, result outcome, password string, other error) {\n" +
		body + "\n}\n"
}

type goErrorTextCase struct {
	name string
	body string
	want []syntax.ErrorText
}

func goErrorTextCases() []goErrorTextCase {
	const first = 14
	return slices.Concat([]goErrorTextCase{
		{
			name: "equality with literal on the right",
			body: "\t_ = err.Error() == \"not found\"",
			want: []syntax.ErrorText{{Line: first, Source: "err", Text: "not found"}},
		},
		{
			name: "inequality with literal on the left and chain source",
			body: "\t_ = \"missing\" != result.error.Error()",
			want: []syntax.ErrorText{{Line: first, Source: "result.error", Text: "missing"}},
		},
		{
			name: "strings containment helpers",
			body: "\t_ = strings.Contains(err.Error(), \"missing\")\n" +
				"\t_ = strings.HasPrefix(err.Error(), \"prefix\")\n" +
				"\t_ = strings.HasSuffix(err.Error(), \"suffix\")\n" +
				"\t_ = strings.EqualFold(err.Error(), \"fold\")",
			want: []syntax.ErrorText{
				{Line: first, Source: "err", Text: "missing"},
				{Line: first + 1, Source: "err", Text: "prefix"},
				{Line: first + 2, Source: "err", Text: "suffix"},
				{Line: first + 3, Source: "err", Text: "fold"},
			},
		},
		{
			name: "case and trim calls are looked through",
			body: "\t_ = strings.Contains(strings.ToLower(err.Error()), \"missing\")\n" +
				"\t_ = strings.ToUpper(strings.TrimSpace(result.error.Error())) == \"gone\"",
			want: []syntax.ErrorText{
				{Line: first, Source: "err", Text: "missing"},
				{Line: first + 1, Source: "result.error", Text: "gone"},
			},
		},
		{
			name: "switch records one fact with the first literal case",
			body: "\tswitch err.Error() {\n" +
				"\tcase \"gone\":\n" +
				"\t\t_ = 1\n" +
				"\tcase \"missing\":\n" +
				"\t\t_ = 2\n" +
				"\t}",
			want: []syntax.ErrorText{{Line: first, Source: "err", Text: "gone"}},
		},
		{
			name: "package and local string constants are known text",
			body: "\tconst localKind = \"gone\"\n" +
				"\t_ = err.Error() == packageKind\n" +
				"\t_ = err.Error() != localKind",
			want: []syntax.ErrorText{
				{Line: first + 1, Source: "err", Text: "not found"},
				{Line: first + 2, Source: "err", Text: "gone"},
			},
		},
		{
			name: "raw string literal is known text",
			body: "\t_ = err.Error() == `missing`",
			want: []syntax.ErrorText{{Line: first, Source: "err", Text: "missing"}},
		},
		{
			name: "local alias assigned once from a text form",
			body: "\tmsg := err.Error()\n" +
				"\t_ = msg == \"not found\"",
			want: []syntax.ErrorText{{Line: first + 1, Source: "err", Text: "not found"}},
		},
		{
			name: "local alias through case call",
			body: "\tmsg := strings.TrimSpace(strings.ToLower(err.Error()))\n" +
				"\t_ = \"missing\" == msg",
			want: []syntax.ErrorText{{Line: first + 1, Source: "err", Text: "missing"}},
		},
		{
			name: "local alias assigned twice is not a text form",
			body: "\tmsg := err.Error()\n" +
				"\tmsg = \"other\"\n" +
				"\t_ = msg == \"not found\"",
		},
		{
			name: "nested function sees outer alias",
			body: "\tmsg := err.Error()\n" +
				"\tfn := func() bool { return msg == \"not found\" }\n" +
				"\t_ = fn()",
			want: []syntax.ErrorText{{Line: first + 1, Source: "err", Text: "not found"}},
		},
		{
			name: "blank literal records its fact",
			body: "\t_ = err.Error() == \"\"",
			want: []syntax.ErrorText{{Line: first, Source: "err", Text: ""}},
		},
		{
			name: "call result receiver is not a chain",
			body: "\t_ = get().Error() == \"not found\"",
		},
		{
			name: "competing error text is not known text",
			body: "\t_ = err.Error() == other.Error()",
		},
		{
			name: "parameter and concatenated text are not known",
			body: "\t_ = strings.Contains(err.Error(), password)\n" +
				"\t_ = err.Error() == \"not \"+\"found\"",
		},
		{
			name: "out of scope helpers and regexp calls record nothing",
			body: "\t_, _ = strings.CutPrefix(err.Error(), \"x\")\n" +
				"\t_ = strings.TrimPrefix(err.Error(), \"x\")\n" +
				"\t_ = strings.ReplaceAll(err.Error(), \"x\", \"y\")\n" +
				"\t_ = regexp.MustCompile(\"x\").MatchString(err.Error())\n" +
				"\t_ = errors.Is(err, other)",
		},
	}, goFix2Cases())
}

func TestCollectErrorTextsGo(t *testing.T) {
	t.Parallel()

	testCases := goErrorTextCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := goErrorTextSource(testCase.body)
			got := summarizeSource(t, source, plainSource(), "example.com/acme").ErrorTexts
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
