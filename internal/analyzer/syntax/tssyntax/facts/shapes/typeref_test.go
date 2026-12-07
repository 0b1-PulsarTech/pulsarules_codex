package shapes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type kindCase struct {
	name     string
	field    string
	wantKind syntax.TypeKind
	wantRefs []syntax.TypeRef
}

func TestCollect_KindAndRefs(t *testing.T) {
	t.Parallel()

	const head = "import type { Money } from './money';\nimport { Line as Row } from '@/line';\n" +
		"import * as ns from 'lib';\nimport Def from 'pkg';\ntype Local = { a: string };\n"
	testCases := []kindCase{
		{name: "string is basic", field: "string", wantKind: syntax.KindBasic},
		{name: "literal is basic", field: "'a'", wantKind: syntax.KindBasic},
		{name: "any is interface", field: "any", wantKind: syntax.KindInterface},
		{
			name: "arrow type is func", field: "(a: Local) => void", wantKind: syntax.KindFunc,
			wantRefs: []syntax.TypeRef{{Name: "Local"}},
		},
		{name: "type literal is interface", field: "{ a: number }", wantKind: syntax.KindInterface},
		{name: "array is collection", field: "string[]", wantKind: syntax.KindCollection},
		{name: "readonly array", field: "readonly string[]", wantKind: syntax.KindCollection},
		{
			name: "Map is collection with both refs", field: "Map<string, Local>",
			wantKind: syntax.KindCollection, wantRefs: []syntax.TypeRef{{Name: "Local"}},
		},
		{
			name:     "Record collection",
			field:    "Record<string, Money>",
			wantKind: syntax.KindCollection,
			wantRefs: []syntax.TypeRef{{Package: "./money", Name: "Money"}},
		},
		{
			name: "relative import", field: "Money", wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Package: "./money", Name: "Money"}},
		},
		{
			name:     "aliased import keeps the exported name",
			field:    "Row[]",
			wantKind: syntax.KindCollection,
			wantRefs: []syntax.TypeRef{{Package: "@/line", Name: "Line"}},
		},
		{
			name: "namespace import", field: "ns.Tag", wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Package: "lib", Name: "Tag"}},
		},
		{
			name: "default import bare specifier", field: "Def", wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Package: "pkg", Name: "Def"}},
		},
		{
			name: "local declaration", field: "Local", wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Name: "Local"}},
		},
		{
			name:     "optional union is stripped",
			field:    "Local | undefined",
			wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Name: "Local"}},
		},
		{
			name: "real union is other", field: "Local | Money", wantKind: syntax.KindOther,
			wantRefs: []syntax.TypeRef{{Name: "Local"}, {Package: "./money", Name: "Money"}},
		},
		{name: "literal union is basic", field: "'md' | 'sm' | null", wantKind: syntax.KindBasic},
		{name: "a global gives no ref", field: "Date", wantKind: syntax.KindNamed},
		{
			name:     "duplicates collapse",
			field:    "Map<Local, Local>",
			wantKind: syntax.KindCollection,
			wantRefs: []syntax.TypeRef{{Name: "Local"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, head+"interface A { f: "+testCase.field+" }\n")
			field := got[len(got)-1].Fields[0]
			if field.Kind != testCase.wantKind || !slices.Equal(field.Refs, testCase.wantRefs) {
				t.Fatalf("%q = %q %v, want %q %v",
					testCase.field, field.Kind, field.Refs, testCase.wantKind, testCase.wantRefs)
			}
		})
	}
}

func TestCollect_TypeParametersGiveNoRef(t *testing.T) {
	t.Parallel()

	got := collect(t, "interface Box<Item> { value: Item; list: Item[] }\n")
	for _, field := range got[0].Fields {
		if len(field.Refs) != 0 {
			t.Fatalf("field %s Refs = %v, want none", field.Name, field.Refs)
		}
	}
	if got[0].Fields[0].Kind != syntax.KindOther {
		t.Fatalf("Kind = %q, want other", got[0].Fields[0].Kind)
	}
}
