package shapes

import (
	"maps"
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collect(t *testing.T, text string) []syntax.Shape {
	t.Helper()

	return Collect(tsparse.Parse(text, core.ScriptKindTS), text)
}

type shapeKey struct {
	Name          string
	Line, EndLine int
	Kind          syntax.ShapeKind
	Wire          bool
}

type fieldKey struct {
	Name, Type string
	Line       int
	Bool       bool
	Embedded   bool
	Kind       syntax.TypeKind
}

func fieldKeyOf(field syntax.ShapeField) fieldKey {
	return fieldKey{field.Name, field.Type, field.Line, field.Bool, field.Embedded, field.Kind}
}

func equalShapes(got, want []syntax.Shape) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.Shape) bool {
		leftKey := shapeKey{left.Name, left.Line, left.EndLine, left.Kind, left.Wire}
		rightKey := shapeKey{right.Name, right.Line, right.EndLine, right.Kind, right.Wire}
		return leftKey == rightKey && slices.EqualFunc(left.Fields, right.Fields, equalFields)
	})
}

func equalFields(left, right syntax.ShapeField) bool {
	return fieldKeyOf(left) == fieldKeyOf(right) && slices.Equal(left.Refs, right.Refs) &&
		slices.Equal(left.Tags, right.Tags)
}

type shapeCase struct {
	name string
	text string
	want []syntax.Shape
}

func runCases(t *testing.T, testCases []shapeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.text)
			if !equalShapes(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Declarations(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "interface with an extends base and a bool",
			text: "import { Base, Store, Db } from './b';\n" +
				"interface Order extends Base {\n  id: string;\n  paid: boolean;\n  run(): void;\n}\n",
			want: []syntax.Shape{{
				Name: "Order", Line: 2, EndLine: 6, Kind: syntax.ShapeInterface,
				Fields: []syntax.ShapeField{
					{
						Name: "Base", Type: "Base", Line: 2, Embedded: true, Kind: syntax.KindNamed,
						Refs: []syntax.TypeRef{{Package: "./b", Name: "Base"}},
					},
					{Name: "id", Type: "string", Line: 3, Kind: syntax.KindBasic},
					{Name: "paid", Type: "boolean", Line: 4, Bool: true, Kind: syntax.KindBasic},
				},
			}},
		},
		{
			name: "type literal alias",
			text: "type Line = {\n  sku: string;\n  qty?: number;\n};\n",
			want: []syntax.Shape{{
				Name: "Line", Line: 1, EndLine: 4, Kind: syntax.ShapeInterface,
				Fields: []syntax.ShapeField{
					{Name: "sku", Type: "string", Line: 2, Kind: syntax.KindBasic},
					{Name: "qty", Type: "number", Line: 3, Kind: syntax.KindBasic},
				},
			}},
		},
		{
			name: "intersection embeds the references",
			text: "import { Base, Store, Db } from './b';\n" +
				"type Full = Base & {\n  extra: string;\n};\n",
			want: []syntax.Shape{{
				Name: "Full", Line: 2, EndLine: 4, Kind: syntax.ShapeInterface,
				Fields: []syntax.ShapeField{
					{
						Name: "Base", Type: "Base", Line: 2, Embedded: true, Kind: syntax.KindNamed,
						Refs: []syntax.TypeRef{{Package: "./b", Name: "Base"}},
					},
					{Name: "extra", Type: "string", Line: 3, Kind: syntax.KindBasic},
				},
			}},
		},
		{
			name: "class properties and parameter properties",
			text: "import { Base, Store, Db } from './b';\n" +
				"class Repo extends Store {\n  static count: number;\n  name: string;\n" +
				"  untyped = 1;\n  constructor(private readonly db: Db, plain: string) {}\n}\n",
			want: []syntax.Shape{{
				Name: "Repo", Line: 2, EndLine: 7, Kind: syntax.ShapeClass,
				Fields: []syntax.ShapeField{
					{
						Name:     "Store",
						Type:     "Store",
						Line:     2,
						Embedded: true,
						Kind:     syntax.KindNamed,
						Refs:     []syntax.TypeRef{{Package: "./b", Name: "Store"}},
					},
					{Name: "name", Type: "string", Line: 4, Kind: syntax.KindBasic},
					{
						Name: "db", Type: "Db", Line: 6, Kind: syntax.KindNamed,
						Refs: []syntax.TypeRef{{Package: "./b", Name: "Db"}},
					},
				},
			}},
		},
		{
			name: "a union alias is not a shape",
			text: "type Id = string | number;\n",
		},
	}
	runCases(t, testCases)
}

func TestCollect_PrivateFields(t *testing.T) {
	t.Parallel()

	const text = "class Box {\n  open: string;\n  private own: string;\n  protected kept: string;\n" +
		"  #hidden: string;\n  constructor(private given: string) {}\n}\n"
	got := map[string]bool{}
	for _, field := range collect(t, text)[0].Fields {
		got[field.Name] = field.Private
	}
	want := map[string]bool{
		"open": false, "own": true, "kept": true, "#hidden": true, "given": true,
	}
	if !maps.Equal(got, want) {
		t.Fatalf("private fields = %v, want %v", got, want)
	}
}
