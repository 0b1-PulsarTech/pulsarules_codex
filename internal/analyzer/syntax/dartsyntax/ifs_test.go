package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestIfTrees(t *testing.T) {
	t.Parallel()

	const path = "lib/ifs.dart"
	contents := map[string]string{path: "void f() {\n" +
		"  if (a) {\n    if (b) if (c) g();\n  } else if (d) {\n    if (e) {}\n" +
		"  } else {\n    if (h) {}\n  }\n" +
		"  for (final x in y) {\n    if (a) {\n      g(() {\n        if (b) {}\n      });\n    }\n  }\n" +
		"  final list = [if (a) 1 else 2];\n}\n"}
	want := []syntax.IfTree{
		{Line: 2, NestedDepths: []int{1, 2, 1, 1}, ElseArms: 2},
		{Line: 10, NestedDepths: []int{1}},
	}

	file := summarizeInline(t, contents)[path]
	same := func(left, right syntax.IfTree) bool {
		return left.Line == right.Line && left.ElseArms == right.ElseArms &&
			slices.Equal(left.NestedDepths, right.NestedDepths)
	}
	if file == nil || !slices.EqualFunc(file.Ifs, want, same) {
		t.Fatalf("file = %+v, want ifs %+v", file, want)
	}
}
