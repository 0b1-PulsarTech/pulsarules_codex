package signatures

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestClosures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Function
	}{
		{name: "no literal", body: "package pkg\n\nfunc run() {}\n"},
		{
			name: "literal in a function with a first statement",
			body: "package pkg\n\nfunc run() {\n\tfn := func() (int, error) {\n\t\t// c\n" +
				"\t\treturn 0, nil\n\t}\n}\n",
			want: []syntax.Function{
				{
					Name:           "function literal",
					Kind:           syntax.FuncClosure,
					Line:           4,
					BodyStart:      4,
					BodyEnd:        7,
					FirstStatement: 6,
					Results:        []syntax.Result{{Type: "int"}, {Type: "error"}},
				},
			},
		},
		{
			name: "package level and nested literals with empty bodies",
			body: "package pkg\n\nvar top = func() {}\n\nfunc run() {\n\tfunc() {\n" +
				"\t\tfunc() {}()\n\t}()\n}\n",
			want: []syntax.Function{
				{
					Name:      "function literal",
					Kind:      syntax.FuncClosure,
					Line:      3,
					BodyStart: 3,
					BodyEnd:   3,
				},
				{
					Name: "function literal", Kind: syntax.FuncClosure, Line: 6, BodyStart: 6,
					BodyEnd: 8, FirstStatement: 7,
				},
				{
					Name:      "function literal",
					Kind:      syntax.FuncClosure,
					Line:      7,
					BodyStart: 7,
					BodyEnd:   7,
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := parseClosures(t, testCase.body)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("closures = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_FirstStatement(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   int
	}{
		{"empty body", "package p\n\nfunc f() {}\n", 0},
		{"statement on its own line", "package p\n\nfunc f() {\n\t// c\n\tprintln()\n}\n", 5},
		{"statement on the opening line", "package p\n\nfunc f() { println() }\n", 3},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if got := funcs[0].FirstStatement; got != testCase.want {
				t.Fatalf("FirstStatement = %d, want %d", got, testCase.want)
			}
		})
	}
}

func parseClosures(t *testing.T, source string) []syntax.Function {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Closures(cache.FileSet(), file)
}
