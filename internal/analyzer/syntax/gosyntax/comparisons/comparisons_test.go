package comparisons

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, body string) []syntax.Comparison {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte("package p\n\nfunc run() bool {\n"+body+"}\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func fields(pairs ...string) []syntax.ComparedField {
	out := make([]syntax.ComparedField, 0, len(pairs)/2)
	for idx := range len(pairs) / 2 {
		pair := pairs[2*idx : 2*idx+2]
		out = append(out, syntax.ComparedField{Root: pair[0], Field: pair[1]})
	}
	return out
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Comparison
	}{
		{
			name: "or chain of inequalities",
			body: "\treturn got.ID != \"a\" || got.Kind != \"k\" || got.Count != 1\n",
			want: []syntax.Comparison{{
				Line: 4, Op: "||", Operands: fields("got", "ID", "got", "Kind", "got", "Count"),
			}},
		},
		{
			name: "and chain against another value",
			body: "\treturn l.ID == r.ID && l.Kind == r.Kind\n",
			want: []syntax.Comparison{{
				Line: 4, Op: "&&", Operands: fields("l", "ID", "l", "Kind"),
			}},
		},
		{
			name: "negated Equal in an or chain and Equal in an and chain",
			body: "\treturn !a.At.Equal(x) || a.ID != \"a\"\n}\n\nfunc two() bool {\n" +
				"\treturn a.At.Equal(x) && a.ID == \"a\"\n",
			want: []syntax.Comparison{
				{Line: 4, Op: "||", Operands: fields("a", "At", "a", "ID")},
				{Line: 8, Op: "&&", Operands: fields("a", "At", "a", "ID")},
			},
		},
		{
			name: "literal on the left counts the right field",
			body: "\treturn \"a\" != got.ID || \"k\" != got.Kind\n",
			want: []syntax.Comparison{{
				Line: 4, Op: "||", Operands: fields("got", "ID", "got", "Kind"),
			}},
		},
		{
			name: "parenthesised inner chain reported once",
			body: "\treturn (a.X != 1 || a.Y != 2) || a.Z != 3\n",
			want: []syntax.Comparison{{
				Line: 4, Op: "||", Operands: fields("a", "X", "a", "Y", "a", "Z"),
			}},
		},
		{
			name: "zero values and wrong operators are skipped",
			body: "\treturn a.X == \"\" || a.Y == 0 || a.Z != 1\n",
			want: []syntax.Comparison{{Line: 4, Op: "||", Operands: fields("a", "Z")}},
		},
		{
			name: "no field operand yields no comparison",
			body: "\treturn x != y || p != q\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.body)
			if !slices.EqualFunc(got, testCase.want, sameComparison) {
				t.Fatalf("Collect = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func sameComparison(left, right syntax.Comparison) bool {
	return left.Line == right.Line && left.Op == right.Op &&
		slices.Equal(left.Operands, right.Operands)
}
