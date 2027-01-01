package twins

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collected(tb testing.TB, kind core.ScriptKind, text string) []syntax.Twin {
	tb.Helper()

	root := tsparse.Parse(text, kind)
	if got := tsparse.FirstError(root, text); got != "" {
		tb.Fatalf("parse: %s", got)
	}
	return Collect(root, text)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind core.ScriptKind
		text string
		want []string
	}{
		{
			name: "one call a side", kind: core.ScriptKindTS,
			text: "if (ok) {\n  a.push(v);\n} else {\n  b.push(v);\n}\n",
			want: []string{`1/3 if ok {a.push(v)} else {b.push(v)} binds=[] leave=""`},
		},
		{
			name: "bare statements inside a function in javascript", kind: core.ScriptKindJS,
			text: "function f(ok) {\n  if (ok)\n    label = 'a';\n  else label = 'b';\n}\n",
			want: []string{
				`2/4 if ok {label = 'a'} else {label = 'b'} binds=[] leave=""`,
			},
		},
		{
			name: "else on a line of its own", kind: core.ScriptKindTS,
			text: "if (ok) {\n  n++;\n}\nelse\n{\n  m--;\n}\n",
			want: []string{`1/4 if ok {n++} else {m--} binds=[] leave=""`},
		},
		{
			name: "three statements a side", kind: core.ScriptKindTS,
			text: "if (ok) {\n  f();\n  await g();\n  n += 1;\n} else {\n  h();\n  await i();\n" +
				"  n += 2;\n}\n",
			want: []string{
				`1/5 if ok {f(); await g(); n += 1} else {h(); await i(); n += 2} binds=[] leave=""`,
			},
		},
		{
			name: "four statements a side are not read", kind: core.ScriptKindTS,
			text: "if (ok) { a(); a(); a(); a(); } else { b(); b(); b(); b(); }\n",
		},
		{
			name: "sides of different lengths", kind: core.ScriptKindTS,
			text: "if (ok) { a(); a(); } else { b(); }\n",
		},
		{name: "empty sides", kind: core.ScriptKindTS, text: "if (ok) {} else {}\n"},
		{name: "no else", kind: core.ScriptKindTS, text: "if (ok) { a(); }\n"},
		{
			name: "an else if chain is not read", kind: core.ScriptKindTS,
			text: "if (ok) { a(); } else if (no) { b(); } else { c(); }\n",
		},
		{
			name: "a declaration", kind: core.ScriptKindTS,
			text: "if (ok) { const a = 1; } else { const a = 2; }\n",
		},
		{
			name: "a return", kind: core.ScriptKindTS,
			text: "function f() { if (ok) { return 1; } else { return 2; } }\n",
		},
		{
			name: "awaiting what is not a call", kind: core.ScriptKindTS,
			text: "async function f() { if (ok) { await a.first; } else { await a.second; } }\n",
		},
		{
			name: "an expression that does nothing", kind: core.ScriptKindTS,
			text: "if (ok) { a; } else { b; }\n",
		},
		{
			name: "a commonjs export is read once", kind: core.ScriptKindJS,
			text: "if (ok) { exports.a = 1; } else { exports.b = 1; }\n",
			want: []string{`1/1 if ok {exports.a = 1} else {exports.b = 1} binds=[] leave=""`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := syntaxtest.Twins(collected(t, testCase.kind, testCase.text))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Twins = %q, want %q", got, testCase.want)
			}
		})
	}
}
