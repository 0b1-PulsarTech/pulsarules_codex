package deadstatements

import (
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestLeaving(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind string
		want syntax.Exit
		ok   bool
	}{
		{
			name: "return", kind: "return_statement",
			want: syntax.Exit{Kind: syntax.ExitReturn, Token: "return"}, ok: true,
		},
		{
			name: "raise", kind: "raise_statement",
			want: syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}, ok: true,
		},
		{
			name: "break", kind: "break_statement",
			want: syntax.Exit{Kind: syntax.ExitBranch, Token: "break"}, ok: true,
		},
		{
			name: "continue", kind: "continue_statement",
			want: syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}, ok: true,
		},
		{name: "loop", kind: "for_statement"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := Leaving(testCase.kind)
			if ok != testCase.ok || got != testCase.want {
				t.Fatalf("Leaving() = %+v, %v, want %+v, %v", got, ok, testCase.want, testCase.ok)
			}
		})
	}
}

func TestYields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "yield in body", source: "def run():\n    yield 1\n", want: true},
		{name: "yield after return", source: "def run():\n    return\n    yield 1\n", want: true},
		{name: "plain function", source: "def run():\n    return 1\n"},
		{
			name:   "yield in nested function",
			source: "def run():\n    def inner():\n        yield 1\n    return 1\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := yieldsInFirstBlock(t, testCase.source); got != testCase.want {
				t.Fatalf("Yields() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func yieldsInFirstBlock(t *testing.T, source string) bool {
	t.Helper()

	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict([]byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	block := firstNodeOfType(t, tree.RootNode(), lang, "block")
	return Yields(block, lang)
}

func firstNodeOfType(t *testing.T, node *ts.Node, lang *ts.Language, kind string) *ts.Node {
	t.Helper()

	if node.Type(lang) == kind {
		return node
	}
	for idx := range node.NamedChildCount() {
		if found := firstNodeOfType(t, node.NamedChild(idx), lang, kind); found != nil {
			return found
		}
	}
	return nil
}
