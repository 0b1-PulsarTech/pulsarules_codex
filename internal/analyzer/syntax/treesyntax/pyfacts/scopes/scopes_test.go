package scopes

import (
	"reflect"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collectOf(t *testing.T, source string) []syntax.Scope {
	t.Helper()

	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict([]byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, []byte(source))
}

func TestCollect(t *testing.T) {
	t.Parallel()

	const source = `limit = 3
def run(total, items):
    count = 0
    for item in items:
        total = item
        count += total
    names = [count for count in items]
    key = lambda count: count
    def inner(item):
        count = 1
        return count
    return count
`
	want := []syntax.Scope{
		{ID: 1, Line: 2, Names: []syntax.ScopeName{
			{Name: "total", Line: 2, Seq: 1},
			{Name: "items", Line: 2, Seq: 2},
			{Name: "count", Line: 3, Seq: 3},
			{Name: "item", Line: 4, Seq: 4},
			{Name: "names", Line: 7, Seq: 6},
			{Name: "key", Line: 8, Seq: 8},
			{Name: "inner", Line: 9, Seq: 9},
		}},
		{ID: 2, Parent: 1, Line: 7, Names: []syntax.ScopeName{{Name: "count", Line: 7, Seq: 5}}},
		{
			ID: 3, Parent: 1, Line: 8,
			Names: []syntax.ScopeName{{Name: "count", Line: 8, Seq: 7, LiteralParam: true}},
		},
		{ID: 4, Parent: 1, Line: 9, Names: []syntax.ScopeName{
			{Name: "item", Line: 9, Seq: 10}, {Name: "count", Line: 10, Seq: 11},
		}},
	}
	if got := collectOf(t, source); !reflect.DeepEqual(got, want) {
		t.Fatalf("Scopes = %+v, want %+v", got, want)
	}
}

func TestCollectBindings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "typed default and splat parameters",
			source: "def run(a: int, b=1, *rest, **kw): pass\n",
			want:   []string{"a", "b", "rest", "kw"},
		},
		{
			name:   "tuple targets with and except aliases",
			source: "def run():\n    left, (mid, right) = pair()\n    with open(p) as handle:\n        pass\n    try:\n        pass\n    except Error as err:\n        pass\n",
			want:   []string{"left", "mid", "right", "handle", "err"},
		},
		{
			name:   "global and nonlocal names are not local",
			source: "def run():\n    global shared\n    shared = 1\n    own = 2\n",
			want:   []string{"own"},
		},
		{
			name:   "attribute targets and a class body bind nothing",
			source: "def run(self):\n    self.value = 1\n    class Box:\n        field = 1\n",
			want:   []string{"self", "Box"},
		},
		{
			name:   "walrus binds in the enclosing function",
			source: "def run(items):\n    if (size := len(items)) > 1:\n        pass\n",
			want:   []string{"items", "size"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, scope := range collectOf(t, testCase.source) {
				for _, name := range scope.Names {
					got = append(got, name.Name)
				}
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("names = %q, want %q", got, testCase.want)
			}
		})
	}
}
