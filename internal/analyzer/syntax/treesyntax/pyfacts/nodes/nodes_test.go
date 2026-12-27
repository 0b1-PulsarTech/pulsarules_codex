package nodes

import (
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
)

func TestNamed(t *testing.T) {
	t.Parallel()

	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict([]byte("x = 1\ny = 2\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	t.Cleanup(tree.Release)
	root := tree.RootNode()
	leaf := root
	for leaf.NamedChildCount() > 0 {
		leaf = leaf.NamedChild(0)
	}
	testCases := []struct {
		name string
		node *ts.Node
		want int
	}{
		{"module children", root, root.NamedChildCount()},
		{"statement children", root.NamedChild(0), root.NamedChild(0).NamedChildCount()},
		{"leaf node", leaf, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Named(testCase.node)
			if len(got) != testCase.want {
				t.Fatalf("Named() has %d children, want %d", len(got), testCase.want)
			}
			for idx, child := range got {
				if child != testCase.node.NamedChild(idx) {
					t.Fatalf("Named()[%d] is not child %d", idx, idx)
				}
			}
		})
	}
}
