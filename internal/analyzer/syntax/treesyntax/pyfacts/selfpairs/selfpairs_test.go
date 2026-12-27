package selfpairs

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, lines ...string) []syntax.SelfPair {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.SelfPair
	}{
		{
			name:  "property equality",
			lines: []string{"if user.id == user.id:", "    pass"},
			want:  []syntax.SelfPair{{Line: 1, Op: "==", Text: "user.id"}},
		},
		{
			name:  "self inequality",
			lines: []string{"if self.total != self.total:", "    pass"},
			want:  []syntax.SelfPair{{Line: 1, Op: "!=", Text: "self.total"}},
		},
		{
			name:  "identity",
			lines: []string{"node.parent is node.parent"},
			want:  []syntax.SelfPair{{Line: 1, Op: "is", Text: "node.parent"}},
		},
		{
			name:  "negative identity",
			lines: []string{"node.parent is not node.parent"},
			want:  []syntax.SelfPair{{Line: 1, Op: "is not", Text: "node.parent"}},
		},
		{
			name:  "parenthesized sides",
			lines: []string{"if (user.id) == user.id:", "    pass"},
			want:  []syntax.SelfPair{{Line: 1, Op: "==", Text: "user.id"}},
		},
		{
			name:  "assignment to parameter",
			lines: []string{"def rename(self, name):", "    name = name"},
			want:  []syntax.SelfPair{{Line: 2, Op: "=", Text: "name", Plain: true}},
		},
		{
			name: "bare name facts are recorded",
			lines: []string{
				"def f(value, low):",
				"    a = value != value",
				"    b = value == value",
				"    return low >= low",
			},
			want: []syntax.SelfPair{
				{Line: 2, Op: "!=", Text: "value", Plain: true},
				{Line: 3, Op: "==", Text: "value", Plain: true},
				{Line: 4, Op: ">=", Text: "low", Plain: true},
			},
		},
		{
			name:  "property assignment is recorded without plain",
			lines: []string{"key.secret = key.secret"},
			want:  []syntax.SelfPair{{Line: 1, Op: "=", Text: "key.secret"}},
		},
		{
			name:  "function scope is plain",
			lines: []string{"def f(name):", "    name = name"},
			want:  []syntax.SelfPair{{Line: 2, Op: "=", Text: "name", Plain: true}},
		},
		{
			name:  "class scope is not plain",
			lines: []string{"class Box:", "    name = name"},
			want:  []syntax.SelfPair{{Line: 2, Op: "=", Text: "name"}},
		},
		{
			name:  "module scope is not plain",
			lines: []string{"name = name"},
			want:  []syntax.SelfPair{{Line: 1, Op: "=", Text: "name"}},
		},
		{
			name:  "class inside function is not plain",
			lines: []string{"def f():", "    class Box:", "        name = name"},
			want:  []syntax.SelfPair{{Line: 3, Op: "=", Text: "name"}},
		},
		{
			name:  "function inside class is plain",
			lines: []string{"class Box:", "    def f(self, name):", "        name = name"},
			want:  []syntax.SelfPair{{Line: 3, Op: "=", Text: "name", Plain: true}},
		},
		{name: "different property", lines: []string{"if user.id == other.id:", "    pass"}},
		{
			name: "calls",
			lines: []string{
				"next() == next()",
				"user.name() == user.name()",
			},
		},
		{
			name: "indexes",
			lines: []string{
				"row[0] == row[0]",
				`t[" "] > t[""]`,
			},
		},
		{name: "literals", lines: []string{"1 == 1"}},
		{name: "chained comparison", lines: []string{"low < value < low"}},
		{name: "keyword argument", lines: []string{"make(name=name)"}},
		{name: "default parameter", lines: []string{"def call(limit=limit):", "    pass"}},
		{name: "annotated assignment", lines: []string{"total: int = total"}},
		{
			name:  "annotated assignment inside function",
			lines: []string{"def f() -> None:", "    total: int = total"},
		},
		{name: "multiple assignment", lines: []string{"left, right = left, right"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Operators(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.SelfPair
	}{
		{
			name: "backslash continuation equality",
			lines: []string{
				"if user.id == \\",
				"        user.id:",
				"    pass",
			},
			want: []syntax.SelfPair{{Line: 1, Op: "==", Text: "user.id"}},
		},
		{
			name: "comment between operands",
			lines: []string{
				"if (user.id ==  # note",
				"        user.id):",
				"    pass",
			},
			want: []syntax.SelfPair{{Line: 1, Op: "==", Text: "user.id"}},
		},
		{
			name: "backslash continuation negative identity",
			lines: []string{
				"if user.id is not \\",
				"        user.id:",
				"    pass",
			},
			want: []syntax.SelfPair{{Line: 1, Op: "is not", Text: "user.id"}},
		},
		{
			name: "plain operators",
			lines: []string{
				"a.id == a.id",
				"a.id != a.id",
				"a.id is a.id",
				"a.id is not a.id",
				"a.id < a.id",
			},
			want: []syntax.SelfPair{
				{Line: 1, Op: "==", Text: "a.id"},
				{Line: 2, Op: "!=", Text: "a.id"},
				{Line: 3, Op: "is", Text: "a.id"},
				{Line: 4, Op: "is not", Text: "a.id"},
				{Line: 5, Op: "<", Text: "a.id"},
			},
		},
		{
			name: "membership is silent",
			lines: []string{
				"a.id in a.id",
				"a.id not in a.id",
			},
		},
		{name: "three operands", lines: []string{"low < value < low"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
