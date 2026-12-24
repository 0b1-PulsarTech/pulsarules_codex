package scopes

import (
	"reflect"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collectOf(text string) []syntax.Scope {
	return Collect(tsparse.Parse(text, core.ScriptKindTS), text)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	const source = `const limit = 3;
function run(total: number, items: number[]) {
  let count = 0;
  for (const item of items) {
    const total = item;
    count += total;
  }
  items.forEach((count) => print(count));
  try {
    count++;
  } catch (error) {
    print(error);
  }
  return count;
}
`
	want := []syntax.Scope{
		{ID: 1, Line: 2, Names: []syntax.ScopeName{
			{Name: "total", Line: 2, Seq: 1},
			{Name: "items", Line: 2, Seq: 2},
			{Name: "count", Line: 3, Seq: 3},
		}},
		{ID: 2, Parent: 1, Line: 4, Names: []syntax.ScopeName{{Name: "item", Line: 4, Seq: 4}}},
		{ID: 3, Parent: 2, Line: 4, Names: []syntax.ScopeName{{Name: "total", Line: 5, Seq: 5}}},
		{
			ID: 4, Parent: 1, Line: 8,
			Names: []syntax.ScopeName{{Name: "count", Line: 8, Seq: 6, LiteralParam: true}},
		},
		{ID: 5, Parent: 1, Line: 11, Names: []syntax.ScopeName{{Name: "error", Line: 11, Seq: 7}}},
	}
	if got := collectOf(source); !reflect.DeepEqual(got, want) {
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
			name:   "destructured parameters and bindings",
			source: "function run({ a, b: [c] }, ...rest) {\n  const { d, e: f } = pair();\n}\n",
			want:   []string{"a", "c", "rest", "d", "f"},
		},
		{
			name:   "function and class declarations bind in the enclosing scope",
			source: "function run() {\n  function inner(x) {}\n  class Box { size(self) {} }\n}\n",
			want:   []string{"inner", "Box", "x", "self"},
		},
		{
			name:   "a bodyless signature declares no scope",
			source: "declare function make(a: number): void;\n",
		},
		{
			name:   "an expression bodied arrow binds its parameters",
			source: "const twice = (n: number) => n * 2;\n",
			want:   []string{"n"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, scope := range collectOf(testCase.source) {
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
