package selfpairs

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collect(t *testing.T, kind core.ScriptKind, text string) []syntax.SelfPair {
	t.Helper()

	root := tsparse.Parse(text, kind)
	if got := tsparse.FirstError(root, text); got != "" {
		t.Fatalf("parse: %s", got)
	}
	return Collect(root, text)
}

func sharedCases() []struct {
	name string
	text string
	want []syntax.SelfPair
} {
	return []struct {
		name string
		text string
		want []syntax.SelfPair
	}{
		{
			name: "property equality", text: "user.id === user.id;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "===", Text: "user.id"}},
		},
		{
			name: "this inequality", text: "this.line !== this.line;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "!==", Text: "this.line"}},
		},
		{
			name: "parenthesized left side", text: "(user.id) === user.id;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "===", Text: "user.id"}},
		},
		{
			name: "order comparison", text: "range.end <= range.end;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "<=", Text: "range.end"}},
		},
		{
			name: "assignment to parameter", text: "function rename(name) { name = name; }\n",
			want: []syntax.SelfPair{{Line: 1, Op: "=", Text: "name", Plain: true}},
		},
		{
			name: "loose equality", text: "user.id == user.id;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "==", Text: "user.id"}},
		},
		{
			name: "loose inequality", text: "user.id != user.id;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "!=", Text: "user.id"}},
		},
		{
			name: "less than and greater than",
			text: "a.id < a.id;\na.id > a.id;\n",
			want: []syntax.SelfPair{
				{Line: 1, Op: "<", Text: "a.id"},
				{Line: 2, Op: ">", Text: "a.id"},
			},
		},
		{
			name: "greater or equal", text: "low >= low;\n",
			want: []syntax.SelfPair{{Line: 1, Op: ">=", Text: "low", Plain: true}},
		},
		{
			name: "bare name facts are recorded",
			text: "value != value;\nvalue == value;\n",
			want: []syntax.SelfPair{
				{Line: 1, Op: "!=", Text: "value", Plain: true},
				{Line: 2, Op: "==", Text: "value", Plain: true},
			},
		},
		{
			name: "property assignment is recorded without plain",
			text: "location.href = location.href;\nitem.tabIndex = item.tabIndex;\n",
			want: []syntax.SelfPair{
				{Line: 1, Op: "=", Text: "location.href"},
				{Line: 2, Op: "=", Text: "item.tabIndex"},
			},
		},
		{
			name: "bare assignment fact", text: "items = items;\n",
			want: []syntax.SelfPair{{Line: 1, Op: "=", Text: "items", Plain: true}},
		},
		{name: "different property", text: "user.id == other.id;\n"},
		{name: "calls", text: "next() == next();\nuser.name() == user.name();\n"},
		{name: "indexes", text: "row[0] == row[0];\nt[\" \"] > t[\"\"];\n"},
		{name: "literals", text: "1 == 1;\n"},
		{
			name: "default argument", text: "function call(name = name) {}\n",
		},
		{
			name: "object property", text: "const row = { name: name };\n",
		},
		{
			name: "destructuring default", text: "[name = name] = row;\n",
		},
		{
			name: "assignment in a declaration", text: "const x = (name = name);\n",
		},
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	for _, testCase := range sharedCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindTS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_JavaScript(t *testing.T) {
	t.Parallel()

	for _, testCase := range sharedCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindJS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_TypeScriptOnly(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.SelfPair
	}{
		{name: "non-null assertion", text: "name = name!;\n"},
		{name: "as assertion", text: "name = name as string;\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindTS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_JSDocCast(t *testing.T) {
	t.Parallel()

	const source = "function keep(value) {\n  value = /** @type {string} */ (value);\n}\n"
	root := tsparse.Parse(source, core.ScriptKindJS)
	if got := Collect(root, source); len(got) != 0 {
		t.Fatalf("SelfPairs = %+v, want none", got)
	}

	const control = "function keep(value) {\n  value = (value);\n}\n"
	root = tsparse.Parse(control, core.ScriptKindJS)
	want := []syntax.SelfPair{{Line: 2, Op: "=", Text: "value", Plain: true}}
	if got := Collect(root, control); !slices.Equal(got, want) {
		t.Fatalf("control SelfPairs = %+v, want %+v", got, want)
	}
}
