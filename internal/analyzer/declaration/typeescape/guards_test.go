package typeescape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyze_GuardedCasts(t *testing.T) {
	t.Parallel()

	const guarded = "function f(v: Raw) {\n  if (typeof v !== 'string') return;\n" +
		"  return v as Name;\n}\n"
	const svelte = "<script lang=\"ts\">\n" + guarded + "</script>\n"
	const unguarded = "function f(v: Raw) {\n  return v as Name;\n}\n"
	runScriptCases(t, []scriptCase{
		{
			name:  "membership argument is exempt",
			files: map[string]string{"src/a.ts": "const ok = KINDS.includes(raw as Kind);\n"},
		},
		{name: "early return is exempt", files: map[string]string{"src/a.ts": guarded}},
		{
			name:  "unguarded cast is reported",
			files: map[string]string{"src/a.ts": unguarded},
			want:  []string{"src/a.ts:2 unchecked-cast"},
		},
		{
			name:  "svelte early return is exempt",
			files: map[string]string{"src/a.svelte": svelte},
		},
	})
}

func TestAnalyze_DartGuardedCasts(t *testing.T) {
	t.Parallel()

	const source = "String early(Object raw) {\n  if (raw is! String) return '';\n" +
		"  return raw as String;\n}\n" +
		"String mapped(String text) {\n" +
		"  return text.replaceAllMapped(RegExp('a'), (match) => (match as RegExpMatch).group(0)!);\n}\n"
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	want := []string{"lib/src/a.dart:6 unchecked-cast"}
	if got := run(ctx, nil); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
