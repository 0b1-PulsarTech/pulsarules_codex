package twins

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
)

func collected(tb testing.TB, body string) []syntax.Twin {
	tb.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", "package x\n\n"+body, parser.SkipObjectResolution)
	if err != nil {
		tb.Fatalf("parse: %v", err)
	}
	return Collect(fset, file)
}

type collectCase struct {
	name string
	body string
	want []string
}

func collectCases() []collectCase {
	const pair = "if ok {\n\t\ta = 1\n\t} else {\n\t\tb = 1\n\t}"
	return []collectCase{
		{
			name: "one statement a side",
			body: "func run(ok bool) (a, b int) {\n\t" + pair + "\n\treturn\n}\n",
			want: []string{`4/6 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "three statements a side",
			body: "func run() {\n\tif ok {\n\t\ta++\n\t\tch <- 1\n\t\tf()\n" +
				"\t} else {\n\t\tb--\n\t\tch <- 2\n\t\tg()\n\t}\n}\n",
			want: []string{
				`4/8 if ok {a++; ch <- 1; f()} else {b--; ch <- 2; g()} binds=[] leave="return"`,
			},
		},
		{
			name: "four statements a side are not read",
			body: "func run() {\n\tif ok {\n\t\ta()\n\t\ta()\n\t\ta()\n\t\ta()\n" +
				"\t} else {\n\t\tb()\n\t\tb()\n\t\tb()\n\t\tb()\n\t}\n}\n",
		},
		{
			name: "sides of different lengths",
			body: "func run() {\n\tif ok {\n\t\ta()\n\t\ta()\n\t} else {\n\t\tb()\n\t}\n}\n",
		},
		{
			name: "an else if chain is not read",
			body: "func run() {\n\tif ok {\n\t\ta()\n\t} else if no {\n\t\tb()\n" +
				"\t} else {\n\t\tc()\n\t}\n}\n",
		},
		{
			name: "no else",
			body: "func run() {\n\tif ok {\n\t\ta()\n\t}\n}\n",
		},
		{
			name: "a statement that declares",
			body: "func run() {\n\tif ok {\n\t\ta := 1\n\t} else {\n\t\ta := 2\n\t}\n}\n",
		},
		{
			name: "a statement that returns",
			body: "func run() {\n\tif ok {\n\t\treturn\n\t} else {\n\t\treturn\n\t}\n}\n",
		},
		{
			name: "a deferred call",
			body: "func run() {\n\tif ok {\n\t\tdefer a()\n\t} else {\n\t\tdefer b()\n\t}\n}\n",
		},
		{
			name: "names bound by the if",
			body: "func run() {\n\tif v, ok := get(); ok {\n\t\ta(v)\n\t} else {\n\t\tb(v)\n\t}\n}\n",
			want: []string{`4/6 if ok {a(v)} else {b(v)} binds=[v ok] leave="return"`},
		},
		{
			name: "the last statement of a loop body",
			body: "func run() int {\n\tfor range 3 {\n\t\t" + pair + "\n\t}\n\treturn 0\n}\n",
			want: []string{`5/7 if ok {a = 1} else {b = 1} binds=[] leave="loop"`},
		},
		{
			name: "the last statement of an if that ends the loop",
			body: "func run() {\n\tfor {\n\t\tif on {\n\t\t\t" + pair + "\n\t\t}\n\t}\n}\n",
			want: []string{`6/8 if ok {a = 1} else {b = 1} binds=[] leave="loop"`},
		},
		{
			name: "the last statement of a case that ends the loop",
			body: "func run() {\n\tfor {\n\t\tswitch on {\n\t\tcase 1:\n\t\t\t" + pair +
				"\n\t\t}\n\t}\n}\n",
			want: []string{`7/9 if ok {a = 1} else {b = 1} binds=[] leave="loop"`},
		},
		{
			name: "the last statement of a function without result",
			body: "func run() {\n\t" + pair + "\n}\n",
			want: []string{`4/6 if ok {a = 1} else {b = 1} binds=[] leave="return"`},
		},
		{
			name: "the last statement of a function with a result",
			body: "func run() (a int) {\n\t" + pair + "\n}\n",
			want: []string{`4/6 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "the last statement of an anonymous function without result",
			body: "func run() int {\n\tf(func() {\n\t\t" + pair + "\n\t})\n\treturn 0\n}\n",
			want: []string{`5/7 if ok {a = 1} else {b = 1} binds=[] leave="return"`},
		},
		{
			name: "the last statement of an anonymous function with a result",
			body: "func run() {\n\tf(func() int {\n\t\t" + pair + "\n\t})\n}\n",
			want: []string{`5/7 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "code after the if",
			body: "func run() {\n\tfor {\n\t\t" + pair + "\n\t\tf()\n\t}\n}\n",
			want: []string{`5/7 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "code after the enclosing block",
			body: "func run() {\n\tif on {\n\t\t" + pair + "\n\t}\n\tf()\n}\n",
			want: []string{`5/7 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "a function literal at package level is not read",
			body: "var run = func() {\n\t" + pair + "\n}\n",
		},
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	for _, testCase := range collectCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := syntaxtest.Twins(collected(t, testCase.body))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Twins = %q, want %q", got, testCase.want)
			}
		})
	}
}
