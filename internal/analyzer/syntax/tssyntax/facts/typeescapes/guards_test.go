package typeescapes

import (
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestCollectGuards(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.CastGuard
	}{
		{
			name: "includes argument",
			text: "const ok = KINDS.includes(raw as Kind);\n",
			want: []syntax.CastGuard{syntax.GuardMembership},
		},
		{
			name: "has argument",
			text: "const ok = seen.has(raw as Kind);\n",
			want: []syntax.CastGuard{syntax.GuardMembership},
		},
		{
			name: "other call argument is unguarded",
			text: "const ok = load(raw as Kind);\n",
			want: []syntax.CastGuard{syntax.GuardNone},
		},
		{
			name: "typeof early return",
			text: "function f(v: Raw) {\n  if (typeof v !== 'string') {\n    return;\n  }\n" +
				"  return v as Name;\n}\n",
			want: []syntax.CastGuard{syntax.GuardEarlyExit},
		},
		{
			name: "negated includes early throw",
			text: "function f(v: string) {\n  if (!KINDS.includes(v)) throw new Error('x');\n" +
				"  return v as Kind;\n}\n",
			want: []syntax.CastGuard{syntax.GuardEarlyExit},
		},
		{
			name: "instanceof in a disjunction",
			text: "function f(v: Raw, w: Raw) {\n" +
				"  if (!(v instanceof Box) || w == null) return;\n  return v as Box;\n}\n",
			want: []syntax.CastGuard{syntax.GuardEarlyExit},
		},
		{
			name: "guard of another identifier",
			text: "function f(v: Raw, w: Raw) {\n  if (typeof w !== 'string') return;\n" +
				"  return v as Name;\n}\n",
			want: []syntax.CastGuard{syntax.GuardNone},
		},
		{
			name: "guard without an exit",
			text: "function f(v: Raw) {\n  if (typeof v !== 'string') {\n    log(v);\n  }\n" +
				"  return v as Name;\n}\n",
			want: []syntax.CastGuard{syntax.GuardNone},
		},
		{
			name: "cast before the guard",
			text: "function f(v: Raw) {\n  const early = v as Name;\n" +
				"  if (typeof v !== 'string') return;\n  return early;\n}\n",
			want: []syntax.CastGuard{syntax.GuardNone},
		},
		{
			name: "guard in a conjunction proves nothing",
			text: "function f(v: Raw, w: Raw) {\n" +
				"  if (typeof v !== 'string' && w) return;\n  return v as Name;\n}\n",
			want: []syntax.CastGuard{syntax.GuardNone},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if len(got) != len(testCase.want) {
				t.Fatalf("Collect() = %+v, want %d casts", got, len(testCase.want))
			}
			for idx, escape := range got {
				if escape.Guard != testCase.want[idx] {
					t.Fatalf("cast %d Guard = %q, want %q", idx, escape.Guard, testCase.want[idx])
				}
			}
		})
	}
}
