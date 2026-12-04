package gosyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestNumbers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Number
	}{
		{
			name: "literals in a function body carry the function name",
			body: "package x\n\nfunc run() float64 {\n\tcount := 42\n\treturn 2.5 + float64(count)\n}\n",
			want: []syntax.Number{
				{Value: "42", Func: "run", Line: 4}, {Value: "2.5", Func: "run", Line: 5},
			},
		},
		{
			name: "const block inside a function is skipped",
			body: "package x\n\nfunc run() int {\n\tconst (\n\t\tlimit = 7\n\t)\n\tconst top = 8\n\treturn 9\n}\n",
			want: []syntax.Number{{Value: "9", Func: "run", Line: 8}},
		},
		{
			name: "package level declarations are not walked",
			body: "package x\n\nconst limit = 7\n\nvar table = []int{3, 4}\n\nfunc run() {}\n",
		},
		{
			name: "strconv bit size slot is exempt, other slots are not",
			body: "package x\n\nimport \"strconv\"\n\nfunc run() {\n" +
				"\t_, _ = strconv.ParseInt(\"5\", 36, 64)\n\t_, _ = strconv.ParseFloat(\"5\", 32)\n}\n",
			want: []syntax.Number{{Value: "36", Func: "run", Line: 6}},
		},
		{
			name: "aliased strconv import is still exempt",
			body: "package x\n\nimport conv \"strconv\"\n\nfunc run() {\n\t_, _ = conv.ParseUint(\"5\", 10, 64)\n}\n",
			want: []syntax.Number{{Value: "10", Func: "run", Line: 6}},
		},
		{
			name: "a local value named strconv does not exempt",
			body: "package x\n\nimport \"strconv\"\n\nfunc run(strconv parser) {\n\t_, _ = strconv.ParseInt(\"5\", 10, 77)\n}\n",
			want: []syntax.Number{
				{Value: "10", Func: "run", Line: 6}, {Value: "77", Func: "run", Line: 6},
			},
		},
		{
			name: "octal literals are exempt",
			body: "package x\n\nfunc run() {\n\t_ = 0o750\n\t_ = 0O644\n\t_ = 0750\n}\n",
			want: []syntax.Number{{Value: "0750", Func: "run", Line: 6}},
		},
		{
			name: "closure literals belong to the declaring function",
			body: "package x\n\nfunc run() {\n\t_ = func() int { return 11 }\n}\n",
			want: []syntax.Number{{Value: "11", Func: "run", Line: 4}},
		},
		{
			name: "method name and bodyless declarations",
			body: "package x\n\ntype T struct{}\n\nfunc (T) check() int { return 13 }\n\nfunc stub(buf [16]byte)\n",
			want: []syntax.Number{{Value: "13", Func: "check", Line: 5}},
		},
		{
			name: "imaginary and rune literals are not numbers",
			body: "package x\n\nfunc run() {\n\t_ = 3i\n\t_ = 'a'\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeSource(t, testCase.body, plainSource(), "").Numbers
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Numbers = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
