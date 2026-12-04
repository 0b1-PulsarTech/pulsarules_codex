package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeComparisons(t *testing.T) {
	t.Parallel()
	const source = `bool same(A a, A b) =>
    a.x == b.x && a.y == b.y && (a.z == b.z && a.w == b.w);
bool differs(A a, A b) => a.x != b.x || a.inner.y != b.y || a.empty != null;
bool offered(M m, int year) =>
    m.dir != Dir.out || m.src != Src.op || m.year == year || m.s != null;
class A {
  @override
  bool operator ==(Object other) =>
      other is A && x == other.x && other.y == y && other.z == z;
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	want := []syntax.Comparison{
		{Line: 2, Op: "&&", Operands: []syntax.ComparedField{
			{Root: "a", Field: "x"},
			{Root: "a", Field: "y"},
			{Root: "a", Field: "z"},
			{Root: "a", Field: "w"},
		}},
		{Line: 3, Op: "||", Operands: []syntax.ComparedField{
			{Root: "a", Field: "x"}, {Root: "a.inner", Field: "y"},
		}},
	}
	if !slices.EqualFunc(file.Comparisons, want, func(got, exp syntax.Comparison) bool {
		return got.Line == exp.Line && got.Op == exp.Op && slices.Equal(got.Operands, exp.Operands)
	}) {
		t.Fatalf("Comparisons = %+v, want %+v", file.Comparisons, want)
	}
}
