package shapes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, body string) []syntax.Shape {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte("package p\n\n"+body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file, localPkg)
}

type shapeCase struct {
	name string
	body string
	want []syntax.Shape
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
}

func equalShapes(got, want []syntax.Shape) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.Shape) bool {
		leftKey := shapeKey{left.Name, left.Line, left.EndLine, left.Kind, left.Wire}
		rightKey := shapeKey{right.Name, right.Line, right.EndLine, right.Kind, right.Wire}
		return leftKey == rightKey && slices.EqualFunc(left.Fields, right.Fields, equalFields)
	})
}

func equalFields(left, right syntax.ShapeField) bool {
	leftKey := fieldKey{left.Name, left.Type, left.Line, left.Bool, left.Embedded}
	rightKey := fieldKey{right.Name, right.Type, right.Line, right.Bool, right.Embedded}
	return leftKey == rightKey && slices.Equal(left.Tags, right.Tags)
}

func runCases(t *testing.T, testCases []shapeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.body)
			if !equalShapes(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "plain fields and a bool",
			body: "type Pool struct {\n\tSize int\n\tIsOpen bool\n}\n",
			want: []syntax.Shape{{
				Name: "Pool", Line: 3, EndLine: 6, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "Size", Type: "int", Line: 4},
					{Name: "IsOpen", Type: "bool", Line: 5, Bool: true},
				},
			}},
		},
		{
			name: "multi-name field expands per name",
			body: "type Box struct {\n\ta, b int\n}\n",
			want: []syntax.Shape{{
				Name: "Box", Line: 3, EndLine: 5, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "a", Type: "int", Line: 4},
					{Name: "b", Type: "int", Line: 4},
				},
			}},
		},
		{
			name: "embedded values pointers selectors and generics",
			body: "type Outer struct {\n\tBase\n\t*Ptr\n\tio.Reader\n\tList[int]\n}\n",
			want: []syntax.Shape{{
				Name: "Outer", Line: 3, EndLine: 8, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "Base", Type: "Base", Line: 4, Embedded: true},
					{Name: "Ptr", Type: "*Ptr", Line: 5, Embedded: true},
					{Name: "Reader", Type: "io.Reader", Line: 6, Embedded: true},
					{Name: "List", Type: "List[int]", Line: 7, Embedded: true},
				},
			}},
		},
		{
			name: "generic struct",
			body: "type Pair[K comparable, V any] struct {\n\tKey K\n\tVal V\n}\n",
			want: []syntax.Shape{{
				Name: "Pair", Line: 3, EndLine: 6, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "Key", Type: "K", Line: 4},
					{Name: "Val", Type: "V", Line: 5},
				},
			}},
		},
	}
	runCases(t, testCases)
}

func TestCollect_Tags(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "wire tags mark the shape",
			body: "type Row struct {\n\tID int `json:\"id\"`\n\tName string `json:\"name\" db:\"name\"`\n}\n",
			want: []syntax.Shape{{
				Name: "Row", Line: 3, EndLine: 6, Kind: syntax.ShapeStruct, Wire: true,
				Fields: []syntax.ShapeField{
					{Name: "ID", Type: "int", Line: 4, Tags: []string{"json"}},
					{Name: "Name", Type: "string", Line: 5, Tags: []string{"json", "db"}},
				},
			}},
		},
		{
			name: "config tags do not mark the shape wire",
			body: "type Conf struct {\n\tHost string `yaml:\"host\"`\n\tPort int `yaml:\"port\"`\n}\n",
			want: []syntax.Shape{{
				Name: "Conf", Line: 3, EndLine: 6, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "Host", Type: "string", Line: 4, Tags: []string{"yaml"}},
					{Name: "Port", Type: "int", Line: 5, Tags: []string{"yaml"}},
				},
			}},
		},
		{
			name: "one tagged field in three is not wire",
			body: "type Mixed struct {\n\tA int `json:\"a\"`\n\tB int\n\tC int\n}\n",
			want: []syntax.Shape{{
				Name: "Mixed", Line: 3, EndLine: 7, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "A", Type: "int", Line: 4, Tags: []string{"json"}},
					{Name: "B", Type: "int", Line: 5},
					{Name: "C", Type: "int", Line: 6},
				},
			}},
		},
		{
			name: "anonymous structs and non-struct types are skipped",
			body: "var cfg struct{ A, B int }\n\ntype Alias int\n\ntype Holder struct {\n\tInner struct{ X int }\n}\n",
			want: []syntax.Shape{{
				Name: "Holder", Line: 7, EndLine: 9, Kind: syntax.ShapeStruct,
				Fields: []syntax.ShapeField{
					{Name: "Inner", Type: "struct{X int}", Line: 8},
				},
			}},
		},
		{
			name: "empty struct",
			body: "type Marker struct{}\n",
			want: []syntax.Shape{{Name: "Marker", Line: 3, EndLine: 3, Kind: syntax.ShapeStruct}},
		},
	}
	runCases(t, testCases)
}
