package typeescape

import (
	"testing"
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
