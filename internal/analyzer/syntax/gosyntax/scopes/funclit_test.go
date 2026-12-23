package scopes

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_FunctionLiterals(t *testing.T) {
	t.Parallel()

	testCases := []scopeCase{
		{
			name: "literal block chains to the enclosing function block",
			source: "package foo\n" +
				"func f() {\n" +
				"	num := 1\n" +
				"	defer func(held int) {\n" +
				"		num := held\n" +
				"		_ = num\n" +
				"	}(num)\n" +
				"}\n",
			want: []syntax.Scope{
				{ID: 1, Line: 2, Names: []syntax.ScopeName{{Name: "f", Line: 2, Seq: 1}}},
				{
					ID: 2, Parent: 1, Line: 2,
					Names: []syntax.ScopeName{{Name: "num", Line: 3, Seq: 2}},
				},
				{
					ID: 3, Parent: 2, Line: 4,
					Names: []syntax.ScopeName{
						{Name: "held", Line: 4, Seq: 3, Signature: true},
						{Name: "num", Line: 5, Seq: 4},
					},
				},
			},
		},
		{
			name: "literal in a package value opens a root block",
			source: "package foo\n" +
				"var run = func() {\n" +
				"	num := 1\n" +
				"	_ = num\n" +
				"}\n",
			want: []syntax.Scope{
				{ID: 1, Line: 2, Names: []syntax.ScopeName{{Name: "num", Line: 3, Seq: 1}}},
			},
		},
		{
			name:   "function with no body declares nothing",
			source: "package foo\nfunc f(num int)\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.source); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Scopes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
