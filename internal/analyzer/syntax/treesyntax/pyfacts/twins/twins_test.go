package twins

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
)

func collected(tb testing.TB, text string) []syntax.Twin {
	tb.Helper()

	lang := python.Language()
	source := []byte(text)
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		tb.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "one call a side",
			text: "if ok:\n    first.append(v)\nelse:\n    second.append(v)\n",
			want: []string{
				`1/3 if ok {first.append(v)} else {second.append(v)} binds=[] leave=""`,
			},
		},
		{
			name: "a comment inside the block is not a statement",
			text: "def f():\n    if ok:\n        # keep\n        total = None\n" +
				"    else:\n        # other\n        total = item.size\n",
			want: []string{
				`2/5 if ok {total = None} else {total = item.size} binds=[] leave=""`,
			},
		},
		{
			name: "three statements a side",
			text: "if ok:\n    a()\n    await b()\n    n += 1\nelse:\n    c()\n" +
				"    await d()\n    n += 2\n",
			want: []string{
				`1/5 if ok {a(); await b(); n += 1} else {c(); await d(); n += 2} binds=[] leave=""`,
			},
		},
		{
			name: "four statements a side are not read",
			text: "if ok:\n    a()\n    a()\n    a()\n    a()\nelse:\n    b()\n    b()\n" +
				"    b()\n    b()\n",
		},
		{name: "sides of different lengths", text: "if ok:\n    a()\n    a()\nelse:\n    b()\n"},
		{name: "no else", text: "if ok:\n    a()\n"},
		{
			name: "an elif chain is not read",
			text: "if ok:\n    a()\nelif no:\n    b()\nelse:\n    c()\n",
		},
		{
			name: "a return",
			text: "def f():\n    if ok:\n        return 1\n    else:\n        return 2\n",
		},
		{name: "awaiting nothing that calls", text: "if ok:\n    a\nelse:\n    b\n"},
		{
			name: "the else of a loop is not a branch",
			text: "for x in y:\n    a()\nelse:\n    b()\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := syntaxtest.Twins(collected(t, testCase.text))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Twins = %q, want %q", got, testCase.want)
			}
		})
	}
}
