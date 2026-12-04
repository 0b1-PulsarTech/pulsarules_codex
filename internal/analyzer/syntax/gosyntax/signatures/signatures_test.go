package signatures

import (
	"go/ast"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, source string) ([]syntax.Function, []syntax.Signature) {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var funcs []syntax.Function
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			funcs = append(funcs, syntax.Function{Name: fn.Name.Name})
		}
	}
	return funcs, Collect(cache.FileSet(), file, funcs)
}

func TestCollect_Results(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []syntax.Result
	}{
		{"no results", "package p\n\nfunc f() {}\n", nil},
		{
			"unnamed", "package p\n\nfunc f() (int, error) { return 0, nil }\n",
			[]syntax.Result{{Type: "int"}, {Type: "error"}},
		},
		{
			"named share a type", "package p\n\nfunc f() (low, high int) { return }\n",
			[]syntax.Result{{Name: "low", Type: "int"}, {Name: "high", Type: "int"}},
		},
		{
			"method with a pointer",
			"package p\n\ntype T struct{}\n\nfunc (T) f() *T { return nil }\n",
			[]syntax.Result{{Type: "*T"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if len(funcs) != 1 || !slices.Equal(funcs[0].Results, testCase.want) {
				t.Fatalf("funcs = %+v, want results %+v", funcs, testCase.want)
			}
		})
	}
}

func TestCollect_Signatures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []syntax.Signature
	}{
		{
			"bodiless declaration", "package p\n\nfunc f() (int, int)\n",
			[]syntax.Signature{{Name: "f", Line: 3, Results: pair()}},
		},
		{
			"function literal", "package p\n\nvar f = func() (int, int) { return 0, 0 }\n",
			[]syntax.Signature{{Name: "function literal", Line: 3, Results: pair()}},
		},
		{
			"func type", "package p\n\ntype F func() (int, int)\n",
			[]syntax.Signature{{Name: "F", Line: 3, Results: pair()}},
		},
		{
			"interface method", "package p\n\ntype I interface {\n\tM() (int, int)\n}\n",
			[]syntax.Signature{{Name: "M", Line: 4, Results: pair()}},
		},
		{"embedded interface has no name", "package p\n\ntype I interface{ error }\n", nil},
		{"declaration with a body is a function", "package p\n\nfunc f() {}\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, got := collect(t, testCase.source)
			if !equalSignatures(got, testCase.want) {
				t.Fatalf("Signatures = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func pair() []syntax.Result {
	return []syntax.Result{{Type: "int"}, {Type: "int"}}
}

func equalSignatures(got, want []syntax.Signature) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.Signature) bool {
		return left.Name == right.Name && left.Line == right.Line &&
			slices.Equal(left.Results, right.Results)
	})
}

func TestCollect_TestFuncs(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nimport \"testing\"\n\n"
	testCases := []struct {
		name        string
		source      string
		wantTest    bool
		wantExample bool
	}{
		{"test", head + "func TestX(t *testing.T) {}\n", true, false},
		{"example", head + "func ExampleX() {}\n", true, true},
		{"helper by parameter", head + "func help(t *testing.T) {}\n", true, false},
		{"plain function", head + "func plain() {}\n", false, false},
		{"suite method", head + "type S struct{}\n\nfunc (S) TestA() {}\n", true, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if len(funcs) != 1 || funcs[0].Test != testCase.wantTest ||
				funcs[0].Example != testCase.wantExample {
				t.Fatalf("funcs = %+v", funcs)
			}
		})
	}
}

func TestCaps(t *testing.T) {
	t.Parallel()

	if !Caps.Has(syntax.CapResults | syntax.CapTestFuncs) {
		t.Fatalf("Caps = %v", Caps.Names())
	}
}
