package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestHelperCastGuards(t *testing.T) {
	t.Parallel()

	const source = "String early(Object raw) {\n" +
		"  if (raw is! String) return '';\n" +
		"  return raw as String;\n" +
		"}\n" +
		"String negated(Object raw, List<Object> kinds) {\n" +
		"  if (!kinds.contains(raw)) {\n    throw StateError('x');\n  }\n" +
		"  return raw as String;\n" +
		"}\n" +
		"bool member(Object raw, List<Object> kinds) {\n" +
		"  return kinds.contains(raw as String);\n" +
		"}\n" +
		"String loose(Object raw) {\n" +
		"  return raw as String;\n" +
		"}\n"
	want := []syntax.CastGuard{
		syntax.GuardEarlyExit, syntax.GuardEarlyExit, syntax.GuardMembership, syntax.GuardNone,
	}
	files := summarizeInline(t, map[string]string{"lib/g.dart": source})
	var got []syntax.CastGuard
	for _, escape := range files["lib/g.dart"].TypeEscapes {
		if escape.Kind == syntax.EscapeCast {
			got = append(got, escape.Guard)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("cast guards = %v, want %v", got, want)
	}
}

func TestHelperCastGuardScopes(t *testing.T) {
	t.Parallel()

	const source = "String shadow(Object raw, List<Object> items) {\n" +
		"  if (raw is! String) return '';\n" +
		"  return items.map((raw) => raw as String).join();\n" +
		"}\n" +
		"String reassigned(Object raw, Object other) {\n" +
		"  if (raw is! String) return '';\n" +
		"  raw = other;\n" +
		"  return raw as String;\n" +
		"}\n" +
		"String bare(Object raw, List<Object> kinds) {\n" +
		"  if (!kinds.indexOf(raw)) return '';\n" +
		"  return raw as String;\n" +
		"}\n" +
		"String compared(Object raw, List<Object> kinds) {\n" +
		"  if (kinds.indexOf(raw) == -1) return '';\n" +
		"  return raw as String;\n" +
		"}\n"
	want := []syntax.CastGuard{
		syntax.GuardNone, syntax.GuardNone, syntax.GuardNone, syntax.GuardEarlyExit,
	}
	files := summarizeInline(t, map[string]string{"lib/g.dart": source})
	var got []syntax.CastGuard
	for _, escape := range files["lib/g.dart"].TypeEscapes {
		if escape.Kind == syntax.EscapeCast {
			got = append(got, escape.Guard)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("cast guards = %v, want %v", got, want)
	}
}
