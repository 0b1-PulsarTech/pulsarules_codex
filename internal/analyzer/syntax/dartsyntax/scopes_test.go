package dartsyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeScopes(t *testing.T) {
	t.Parallel()
	const source = `int run(int total, List<int> items) {
  var count = 0;
  for (final item in items) {
    final total = item;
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
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	want := []syntax.Scope{
		{ID: 1, Line: 1, Names: []syntax.ScopeName{
			{Name: "total", Line: 1, Seq: 1}, {Name: "items", Line: 1, Seq: 2},
		}},
		{ID: 2, Parent: 1, Line: 1, Names: []syntax.ScopeName{{Name: "count", Line: 2, Seq: 3}}},
		{ID: 3, Parent: 2, Line: 3, Names: []syntax.ScopeName{{Name: "item", Line: 3, Seq: 4}}},
		{ID: 4, Parent: 3, Line: 3, Names: []syntax.ScopeName{{Name: "total", Line: 4, Seq: 5}}},
		{
			ID: 5, Parent: 2, Line: 7,
			Names: []syntax.ScopeName{{Name: "count", Line: 7, Seq: 6, LiteralParam: true}},
		},
		{ID: 6, Parent: 2, Line: 10, Names: []syntax.ScopeName{{Name: "error", Line: 10, Seq: 7}}},
	}
	if !reflect.DeepEqual(file.Scopes, want) {
		t.Fatalf("Scopes = %+v, want %+v", file.Scopes, want)
	}
}
