package declarations

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collectOf(text string, exported map[string]bool) []syntax.Declaration {
	return Collect(tsparse.Parse(text, core.ScriptKindTS), text, exported)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	const source = `const LIMIT = 3;
const items = [1];
const made = new Thing();
export const PUBLIC = 1;
let total: number = 0;
const helper = () => LIMIT * 2;
function area() { return LIMIT * 2 + items.length; }
class Thing {
  size() { return LIMIT + other.items; }
  field = LIMIT;
}
const FROZEN = ['a'] as const;
declare const AMBIENT: number;
const { first, second } = pair();
`
	want := []syntax.Declaration{
		{
			Name: "LIMIT", Kind: "const", Init: "literal", Line: 1, Private: true,
			Owners: []string{"helper", "area", "size", ""},
		},
		{
			Name: "items", Kind: "final", Init: "composite", Line: 2, Private: true,
			Owners: []string{"area"},
		},
		{Name: "made", Kind: "final", Init: "call", Line: 3, Private: true},
		{Name: "PUBLIC", Kind: "const", Init: "literal", Line: 4},
		{Name: "total", Kind: "var", Type: "number", Init: "literal", Line: 5, Private: true},
		{Name: "FROZEN", Kind: "const", Init: "literal", Line: 12, Private: true},
	}
	got := collectOf(source, nil)
	type declKey struct {
		Name, Kind, Type, Init string
		Line                   int
		Private                bool
	}
	keyOf := func(decl syntax.Declaration) declKey {
		return declKey{decl.Name, decl.Kind, decl.Type, decl.Init, decl.Line, decl.Private}
	}
	if !slices.EqualFunc(got, want, func(have, exp syntax.Declaration) bool {
		return keyOf(have) == keyOf(exp) && slices.Equal(have.Owners, exp.Owners)
	}) {
		t.Fatalf("declarations\n got %+v\nwant %+v", got, want)
	}
}

func TestCollect_ExportList(t *testing.T) {
	t.Parallel()

	got := collectOf("const hidden = 1;\nconst shown = 2;\n", map[string]bool{"shown": true})
	if len(got) != 2 || !got[0].Private || got[1].Private {
		t.Fatalf("declarations = %+v, want hidden private and shown public", got)
	}
}
