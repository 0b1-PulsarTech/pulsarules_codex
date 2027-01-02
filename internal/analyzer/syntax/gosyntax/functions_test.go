package gosyntax

import (
	"fmt"
	"go/ast"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

type functionKey struct {
	name, class                                  string
	kind                                         syntax.FunctionKind
	line, bodyStart, bodyEnd, params, complexity int
	isTestContainer, isNested, isPointer         bool
}

func keyOf(fn syntax.Function) functionKey {
	return functionKey{
		fn.Name, fn.Class, fn.Kind, fn.Line, fn.BodyStart, fn.BodyEnd, fn.Params,
		fn.Complexity, fn.TestContainer, fn.Nested, fn.PointerReceiver,
	}
}

func sameFunction(left, right syntax.Function) bool {
	return slices.Equal(left.Flags, right.Flags) && keyOf(left) == keyOf(right)
}

func TestFunctions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Function
	}{
		{
			name: "plain function",
			body: "package x\n\nfunc run(a int, b, c string) {\n\t_ = a\n}\n",
			want: []syntax.Function{{
				Name: "run", Kind: syntax.FuncFunction, Line: 3, BodyStart: 3, BodyEnd: 5,
				Params: 3, Complexity: 1,
			}},
		},
		{
			name: "method with unnamed params",
			body: "package x\n\ntype T struct{}\n\nfunc (T) run(int, string) {}\n",
			want: []syntax.Function{{
				Name: "run", Class: "T", Kind: syntax.FuncMethod, Line: 5, BodyStart: 5, BodyEnd: 5,
				Params: 2, Complexity: 1,
			}},
		},
		{
			name: "branches including a nested literal",
			body: "package x\n\nfunc run(ok bool, rows []int) {\n" +
				"\tif ok && len(rows) > 0 {\n\t\tfor range rows {\n\t\t}\n\t}\n" +
				"\tfn := func() {\n\t\tif ok || false {\n\t\t}\n\t}\n\t_ = fn\n" +
				"\tswitch {\n\tcase ok:\n\tdefault:\n\t}\n" +
				"\tselect {\n\tcase <-make(chan int):\n\t}\n}\n",
			want: []syntax.Function{
				{
					Name:       "run",
					Kind:       syntax.FuncFunction,
					Line:       3,
					BodyStart:  3,
					BodyEnd:    20,
					Params:     2,
					Complexity: 8,
					Flags:      []syntax.Param{{Name: "ok", Line: 3, Branch: true}},
				},
			},
		},
		{
			name: "bool parameters across lines and groups",
			body: "package x\n\nfunc run(a, b bool, c int,\n\td bool, _ bool, f *bool, e ...bool) {}\n",
			want: []syntax.Function{{
				Name: "run", Kind: syntax.FuncFunction, Line: 3, BodyStart: 4, BodyEnd: 4,
				Params: 7, Complexity: 1,
				Flags: []syntax.Param{
					{Name: "a", Line: 3},
					{Name: "b", Line: 3, Pos: 1},
					{Name: "d", Line: 4, Pos: 3},
					{Name: "_", Line: 4, Pos: 4},
				},
			}},
		},
		{
			name: "method keeps its bool parameter",
			body: "package x\n\ntype T struct{}\n\nfunc (T) run(on bool) {}\n",
			want: []syntax.Function{{
				Name: "run", Class: "T", Kind: syntax.FuncMethod, Line: 5, BodyStart: 5, BodyEnd: 5,
				Params: 1, Complexity: 1, Flags: []syntax.Param{{Name: "on", Line: 5}},
			}},
		},
		{
			name: "receivers behind a pointer and type parameters",
			body: "package x\n\nfunc (one *Set[Item]) add() {}\n" +
				"func (two *(Pair[Key, Value])) add() {}\n",
			want: []syntax.Function{
				{
					Name: "add", Class: "Set", Kind: syntax.FuncMethod,
					Line: 3, BodyStart: 3, BodyEnd: 3, Complexity: 1, PointerReceiver: true,
				},
				{
					Name: "add", Class: "Pair", Kind: syntax.FuncMethod,
					Line: 4, BodyStart: 4, BodyEnd: 4, Complexity: 1, PointerReceiver: true,
				},
			},
		},
		{
			name: "only a pointer receiver is marked",
			body: "package x\n\nfunc (T) byValue() {}\n" +
				"func (one *T) byPointer() {}\n" +
				"func (two (*T)) parenthesized() {}\n" +
				"func run(three *T) {}\n",
			want: []syntax.Function{
				{
					Name: "byValue", Class: "T", Kind: syntax.FuncMethod,
					Line: 3, BodyStart: 3, BodyEnd: 3, Complexity: 1,
				},
				{
					Name: "byPointer", Class: "T", Kind: syntax.FuncMethod,
					Line: 4, BodyStart: 4, BodyEnd: 4, Complexity: 1, PointerReceiver: true,
				},
				{
					Name: "parenthesized", Class: "T", Kind: syntax.FuncMethod,
					Line: 5, BodyStart: 5, BodyEnd: 5, Complexity: 1, PointerReceiver: true,
				},
				{
					Name: "run", Kind: syntax.FuncFunction,
					Line: 6, BodyStart: 6, BodyEnd: 6, Params: 1, Complexity: 1,
				},
			},
		},
		{name: "bodiless declaration is skipped", body: "package x\n\nfunc run()\n"},
		{name: "no functions", body: "package x\n\nvar v int\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeSource(t, testCase.body, plainSource(), "").Functions
			if !slices.EqualFunc(got, testCase.want, sameFunction) {
				t.Fatalf("Functions = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func firstFunc(t *testing.T, source string) *ast.FuncDecl {
	t.Helper()

	_, file := parseSource(t, source)
	fn, ok := file.Decls[0].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("Decls[0] = %T, want *ast.FuncDecl", file.Decls[0])
	}
	return fn
}

func TestSummarizeFile_Outcomes(t *testing.T) {
	t.Parallel()

	got := summarizeSource(
		t,
		"package x\n\nfunc run() (int, error) {\n\treturn 0, nil\n}\n",
		plainSource(),
		"example.com/app",
	)
	want := []failures.Outcome{
		{Line: 4, Values: []failures.ReturnKind{failures.ReturnAbsent, failures.ReturnAbsent}},
	}
	if outcomes := got.Functions[0].Outcomes; fmt.Sprintf(
		"%+v",
		outcomes,
	) != fmt.Sprintf(
		"%+v",
		want,
	) {
		t.Errorf("Outcomes = %+v, want %+v", outcomes, want)
	}
}
