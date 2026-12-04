package declarations

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collectOf(t *testing.T, source string) []syntax.Declaration {
	t.Helper()

	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict([]byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, []byte(source))
}

type declKey struct {
	Name, Kind, Type, Init string
	Line                   int
	Private                bool
}

func keyOf(decl syntax.Declaration) declKey {
	return declKey{decl.Name, decl.Kind, decl.Type, decl.Init, decl.Line, decl.Private}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	const source = `_LIMIT = 3
_ITEMS = [1]
_made = Thing()
PUBLIC = 1
_total: int = 0
__all__ = ['PUBLIC']
T = TypeVar('T')
ROWS = ('a', 'b')
def area():
    return _LIMIT * 2 + len(_ITEMS)
class Box:
    def size(self):
        return _LIMIT + other._ITEMS
    field = _LIMIT
def bump():
    local = 1
    _total = 2
    return local
`
	want := []syntax.Declaration{
		{
			Name: "_LIMIT", Kind: "const", Init: "literal", Line: 1, Private: true,
			Owners: []string{"area", "size", ""},
		},
		{
			Name: "_ITEMS", Kind: "final", Init: "composite", Line: 2, Private: true,
			Owners: []string{"area"},
		},
		{Name: "_made", Kind: "var", Init: "call", Line: 3, Private: true},
		{Name: "PUBLIC", Kind: "const", Init: "literal", Line: 4},
		{Name: "_total", Kind: "var", Type: "int", Init: "literal", Line: 5, Private: true},
		{Name: "ROWS", Kind: "const", Init: "literal", Line: 8, Private: true},
	}
	got := collectOf(t, source)
	if !slices.EqualFunc(got, want, func(have, exp syntax.Declaration) bool {
		return keyOf(have) == keyOf(exp) && slices.Equal(have.Owners, exp.Owners)
	}) {
		t.Fatalf("declarations\n got %+v\nwant %+v", got, want)
	}
}
