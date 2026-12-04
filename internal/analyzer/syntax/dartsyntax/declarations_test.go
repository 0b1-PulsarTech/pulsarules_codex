package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeDeclarations(t *testing.T) {
	t.Parallel()
	const source = `const _limit = 3;
final _items = <int>[1];
final _made = Thing();
const publicName = 1;
int _total = 0;
int area() => _limit * 2;
class Thing {
  int size() => _limit + _items.length + other._items;
  final int _field = _limit;
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	want := []syntax.Declaration{
		{
			Name: "_limit", Kind: "const", Init: "literal", Line: 1, Private: true,
			Owners: []string{"area", "size", ""},
		},
		{
			Name: "_items", Kind: "final", Init: "composite", Line: 2, Private: true,
			Owners: []string{"size"},
		},
		{Name: "_made", Kind: "final", Init: "call", Line: 3, Private: true},
		{Name: "publicName", Kind: "const", Init: "literal", Line: 4},
		{Name: "_total", Kind: "var", Type: "int", Init: "literal", Line: 5, Private: true},
	}
	type declKey struct {
		Name, Kind, Type, Init string
		Line                   int
		Private                bool
	}
	keyOf := func(decl syntax.Declaration) declKey {
		return declKey{decl.Name, decl.Kind, decl.Type, decl.Init, decl.Line, decl.Private}
	}
	same := func(got, exp syntax.Declaration) bool {
		return keyOf(got) == keyOf(exp) && slices.Equal(got.Owners, exp.Owners)
	}
	if !slices.EqualFunc(file.Declarations, want, same) {
		t.Fatalf("Declarations = %+v, want %+v", file.Declarations, want)
	}
}
