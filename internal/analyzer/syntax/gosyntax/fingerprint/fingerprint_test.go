package fingerprint

import (
	"go/ast"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func annotate(t *testing.T, source string) []syntax.Function {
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
	Annotate(cache.FileSet(), file, funcs)
	return funcs
}

func TestAnnotate_Statements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   int
	}{
		{"empty", "package p\n\nfunc f() {}\n", 0},
		{"flat", "package p\n\nfunc f() { a := 1; _ = a; return }\n", 3},
		{
			"nested blocks count their statements",
			"package p\n\nfunc f(x int) {\n\tif x > 0 {\n\t\tx++\n\t}\n\tswitch x {\n\tcase 1:\n\t\tx--\n\t}\n}\n",
			4,
		},
		{
			"closure body is skipped",
			"package p\n\nfunc f() { g := func() { _ = 1; _ = 2 }; g() }\n",
			2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs := annotate(t, testCase.source)
			if len(funcs) != 1 || funcs[0].Statements != testCase.want {
				t.Fatalf("funcs = %+v, want %d statements", funcs, testCase.want)
			}
		})
	}
}

func TestAnnotate_FingerprintEquality(t *testing.T) {
	t.Parallel()

	const base = "package p\n\nfunc f(x int) int { y := x + 1; return y }\n"
	testCases := []struct {
		name   string
		source string
		same   bool
	}{
		{"identical", base, true},
		{
			"comment and position differ",
			"package p\n\n// note\n\n\nfunc f(x int) int { y := x + 1; /* c */ return y }\n",
			true,
		},
		{"literal differs", "package p\n\nfunc f(x int) int { y := x + 2; return y }\n", false},
		{
			"function name is not in the shape",
			"package p\n\nfunc g(x int) int { y := x + 1; return y }\n",
			true,
		},
		{"local name differs", "package p\n\nfunc f(x int) int { z := x + 1; return z }\n", false},
		{"operator differs", "package p\n\nfunc f(x int) int { y := x - 1; return y }\n", false},
	}
	want := annotate(t, base)[0].Fingerprint
	if want == "" {
		t.Fatal("base fingerprint is empty")
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := annotate(t, testCase.source)[0].Fingerprint
			if (got == want) != testCase.same {
				t.Fatalf("fingerprint equal = %v, want %v", got == want, testCase.same)
			}
		})
	}
}

func TestCaps(t *testing.T) {
	t.Parallel()

	if !Caps.Has(syntax.CapFingerprint) {
		t.Fatalf("Caps = %v, want fingerprint", Caps.Names())
	}
}
