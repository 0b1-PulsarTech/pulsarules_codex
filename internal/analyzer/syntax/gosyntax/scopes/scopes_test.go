package scopes

import (
	"go/parser"
	"go/token"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, source string) []syntax.Scope {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "a.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return Collect(fset, file)
}

type scopeCase struct {
	name   string
	source string
	want   []syntax.Scope
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := append(signatureCases(), clauseCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.source); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Scopes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func signatureCases() []scopeCase {
	return []scopeCase{
		{
			name: "signature, reuse, builtin and nested block",
			source: "package foo\n" +
				"func f(ctx int) {\n" +
				"	ctx, span := start(ctx)\n" +
				"	len := 1\n" +
				"	if span > 0 {\n" +
				"		span := 2\n" +
				"	}\n" +
				"}\n",
			want: []syntax.Scope{
				{ID: 1, Line: 2, Names: []syntax.ScopeName{{Name: "f", Line: 2, Seq: 1}}},
				{
					ID: 2, Parent: 1, Line: 2,
					Names: []syntax.ScopeName{
						{Name: "ctx", Line: 2, Seq: 2, Signature: true},
						{Name: "span", Line: 3, Seq: 3},
						{Name: "len", Line: 4, Seq: 4, Builtin: true},
					},
					Reused: []syntax.ScopeName{{Name: "ctx", Line: 3, Seq: 2}},
				},
				{
					ID:     3,
					Parent: 2,
					Line:   5,
					Names:  []syntax.ScopeName{{Name: "span", Line: 6, Seq: 5}},
				},
			},
		},
	}
}

func clauseCases() []scopeCase {
	return []scopeCase{
		{
			name: "range, type switch and select clause bind in their own scopes",
			source: "package foo\n" +
				"func f(x any, ch chan int) {\n" +
				"	for i := range 3 {\n" +
				"		_ = i\n" +
				"	}\n" +
				"	switch v := x.(type) {\n" +
				"	case int:\n" +
				"		n := v\n" +
				"	}\n" +
				"	select {\n" +
				"	case got := <-ch:\n" +
				"		_ = got\n" +
				"	}\n" +
				"}\n",
			want: []syntax.Scope{
				{ID: 1, Line: 2, Names: []syntax.ScopeName{{Name: "f", Line: 2, Seq: 1}}},
				{ID: 2, Parent: 1, Line: 2, Names: []syntax.ScopeName{
					{Name: "x", Line: 2, Seq: 2, Signature: true},
					{Name: "ch", Line: 2, Seq: 3, Signature: true},
				}},
				{
					ID:     3,
					Parent: 2,
					Line:   3,
					Names:  []syntax.ScopeName{{Name: "i", Line: 3, Seq: 4}},
				},
				{
					ID:     4,
					Parent: 2,
					Line:   6,
					Names:  []syntax.ScopeName{{Name: "v", Line: 6, Seq: 5}},
				},
				{
					ID:     5,
					Parent: 4,
					Line:   7,
					Names:  []syntax.ScopeName{{Name: "n", Line: 8, Seq: 6}},
				},
				{
					ID:     6,
					Parent: 2,
					Line:   11,
					Names:  []syntax.ScopeName{{Name: "got", Line: 11, Seq: 7}},
				},
			},
		},
	}
}
