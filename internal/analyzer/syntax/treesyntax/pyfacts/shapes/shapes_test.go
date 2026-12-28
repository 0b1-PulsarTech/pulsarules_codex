package shapes

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, lines ...string) []syntax.Shape {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(
		tree.RootNode(),
		NewQualifier(tree.RootNode(), lang, source, "acme/orders/models.py"),
	)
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

func equalShapes(got, want []syntax.Shape) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.Shape) bool {
		leftKey := shapeKey{left.Name, left.Line, left.EndLine, left.Kind, left.Wire}
		rightKey := shapeKey{right.Name, right.Line, right.EndLine, right.Kind, right.Wire}
		return leftKey == rightKey && slices.EqualFunc(left.Fields, right.Fields, equalFields)
	})
}

func equalFields(left, right syntax.ShapeField) bool {
	leftKey := fieldKey{left.Name, left.Type, left.Line, left.Bool, left.Embedded, left.Kind}
	rightKey := fieldKey{right.Name, right.Type, right.Line, right.Bool, right.Embedded, right.Kind}
	return leftKey == rightKey && slices.Equal(left.Refs, right.Refs)
}

type shapeCase struct {
	name  string
	lines []string
	want  []syntax.Shape
}

func runShapeCases(t *testing.T, testCases []shapeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...)
			if !equalShapes(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_DataclassFields(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{{
		name: "kinds refs and stripping",
		lines: []string{
			"from dataclasses import dataclass",
			"from typing import Callable, ClassVar, Optional",
			"from acme.lib import Row as LibRow",
			"import acme.store as store",
			"",
			"@dataclass",
			"class Order:",
			"    id: int",
			"    paid: bool",
			"    row: LibRow",
			"    rows: list[LibRow]",
			"    parent: \"Order\"",
			"    maybe: Optional[LibRow] = None",
			"    alt: LibRow | None = None",
			"    hook: Callable[[LibRow], str]",
			"    cache: ClassVar[int] = 0",
			"    repo: store.Store",
		},
		want: []syntax.Shape{{
			Name: "Order", Line: 7, EndLine: 17, Kind: syntax.ShapeClass,
			Fields: []syntax.ShapeField{
				{Name: "id", Type: "int", Line: 8, Kind: syntax.KindBasic},
				{Name: "paid", Type: "bool", Line: 9, Bool: true, Kind: syntax.KindBasic},
				{
					Name: "row", Type: "LibRow", Line: 10, Kind: syntax.KindNamed,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
				{
					Name: "rows", Type: "list[LibRow]", Line: 11, Kind: syntax.KindCollection,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
				{
					Name: "parent", Type: "Order", Line: 12, Kind: syntax.KindNamed,
					Refs: []syntax.TypeRef{local("Order")},
				},
				{
					Name: "maybe", Type: "Optional[LibRow]", Line: 13, Kind: syntax.KindNamed,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
				{
					Name: "alt", Type: "LibRow | None", Line: 14, Kind: syntax.KindNamed,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
				{
					Name: "hook", Type: "Callable[[LibRow], str]", Line: 15, Kind: syntax.KindFunc,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
				{
					Name: "repo", Type: "store.Store", Line: 17, Kind: syntax.KindNamed,
					Refs: []syntax.TypeRef{ref("acme.store", "Store")},
				},
			},
		}},
	}}
	runShapeCases(t, testCases)
}

func TestCollect_WrappedAnnotations(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{{
		name: "parenthesised and wrapped annotation text",
		lines: []string{
			"from dataclasses import dataclass",
			"from acme.lib import Row",
			"",
			"@dataclass",
			"class Style:",
			"    color: (",
			"        str | None",
			"    ) = \"x\"",
			"    rows: list[",
			"        Row",
			"    ] = []",
		},
		want: []syntax.Shape{{
			Name: "Style", Line: 5, EndLine: 11, Kind: syntax.ShapeClass,
			Fields: []syntax.ShapeField{
				{Name: "color", Type: "str | None", Line: 6, Kind: syntax.KindBasic},
				{
					Name: "rows", Type: "list[Row]", Line: 9, Kind: syntax.KindCollection,
					Refs: []syntax.TypeRef{ref("acme.lib", "Row")},
				},
			},
		}},
	}}
	runShapeCases(t, testCases)
}

func TestCollect_Frameworks(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{{
		name: "attrs namedtuple pydantic plain and init annotations",
		lines: []string{
			"import attr",
			"from typing import NamedTuple",
			"from pydantic import BaseModel",
			"",
			"@attr.define",
			"class Attr:",
			"    name: str",
			"",
			"class Pair(NamedTuple):",
			"    left: int",
			"",
			"class Dto(BaseModel):",
			"    id: int",
			"",
			"class Plain:",
			"    label: str",
			"",
			"class Service(Dto):",
			"    def __init__(self, repo: Repo, ready: bool) -> None:",
			"        self.repo: Repo = repo",
			"        self.ready: bool = ready",
			"        self.count = 0",
		},
		want: []syntax.Shape{
			{
				Name: "Attr", Line: 6, EndLine: 7, Kind: syntax.ShapeClass,
				Fields: []syntax.ShapeField{
					{Name: "name", Type: "str", Line: 7, Kind: syntax.KindBasic},
				},
			},
			{
				Name: "Pair", Line: 9, EndLine: 10, Kind: syntax.ShapeClass,
				Fields: []syntax.ShapeField{
					{Name: "left", Type: "int", Line: 10, Kind: syntax.KindBasic},
				},
			},
			{
				Name: "Dto", Line: 12, EndLine: 13, Kind: syntax.ShapeClass, Wire: true,
				Fields: []syntax.ShapeField{
					{Name: "id", Type: "int", Line: 13, Kind: syntax.KindBasic},
				},
			},
			{
				Name: "Service", Line: 18, EndLine: 22, Kind: syntax.ShapeClass, Wire: true,
				Fields: []syntax.ShapeField{
					{
						Name: "Dto", Type: "Dto", Line: 18, Embedded: true, Kind: syntax.KindNamed,
						Refs: []syntax.TypeRef{local("Dto")},
					},
					{
						Name: "repo", Type: "Repo", Line: 20, Kind: syntax.KindNamed,
						Refs: []syntax.TypeRef{local("Repo")},
					},
					{Name: "ready", Type: "bool", Line: 21, Bool: true, Kind: syntax.KindBasic},
				},
			},
		},
	}}
	runShapeCases(t, testCases)
}

func TestCollect_TypedDictIsWire(t *testing.T) {
	t.Parallel()

	runShapeCases(t, []shapeCase{{
		name:  "typed dict",
		lines: []string{"from typing import TypedDict", "", "class Row(TypedDict):", "    id: int"},
		want: []syntax.Shape{{
			Name: "Row", Line: 3, EndLine: 4, Kind: syntax.ShapeClass, Wire: true,
			Fields: []syntax.ShapeField{{Name: "id", Type: "int", Line: 4, Kind: syntax.KindBasic}},
		}},
	}})
}
