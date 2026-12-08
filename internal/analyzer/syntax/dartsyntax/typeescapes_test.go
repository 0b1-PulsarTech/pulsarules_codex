package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestHelperTypeEscapes(t *testing.T) {
	t.Parallel()

	const source = "dynamic parse(dynamic raw) {\n" +
		"  final map = raw as Map<String, dynamic>;\n" +
		"  final user = map['user'] as User;\n" +
		"  final plain = raw is User ? raw : null;\n" +
		"  return user;\n" +
		"}\n" +
		"class User {}\n"
	want := []syntax.TypeEscape{
		{Line: 1, Kind: syntax.EscapeUntyped, Text: "dynamic"},
		{Line: 1, Kind: syntax.EscapeUntyped, Text: "dynamic"},
		{Line: 2, Kind: syntax.EscapeCast, Text: "Map<String, dynamic>", Operand: "raw"},
		{Line: 2, Kind: syntax.EscapeUntyped, Text: "dynamic"},
		{Line: 3, Kind: syntax.EscapeCast, Text: "User", Operand: "map['user']"},
	}
	files := summarizeInline(t, map[string]string{"lib/parse.dart": source})
	got := files["lib/parse.dart"].TypeEscapes
	slices.SortStableFunc(
		got,
		func(left, right syntax.TypeEscape) int { return left.Line - right.Line },
	)
	if !slices.Equal(got, want) {
		t.Fatalf("TypeEscapes = %+v, want %+v", got, want)
	}
}
