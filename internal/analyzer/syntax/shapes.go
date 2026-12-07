package syntax

type ShapeKind string

const (
	ShapeStruct    ShapeKind = "struct"
	ShapeClass     ShapeKind = "class"
	ShapeInterface ShapeKind = "interface"
	ShapeRecord    ShapeKind = "record"
)

type TypeKind string

const (
	KindBasic      TypeKind = "basic"
	KindNamed      TypeKind = "named"
	KindFunc       TypeKind = "func"
	KindInterface  TypeKind = "interface"
	KindCollection TypeKind = "collection"
	KindOther      TypeKind = "other"
)

type TypeRef struct {
	Package string
	Name    string
}

type Shape struct {
	Name    string
	Line    int
	EndLine int
	Kind    ShapeKind
	Wire    bool
	Fields  []ShapeField
}

type ShapeField struct {
	Name     string
	Type     string
	Line     int
	Bool     bool
	Embedded bool
	Tags     []string
	Kind     TypeKind
	Refs     []TypeRef
}

func (shape Shape) Span() Span {
	return Span{Line: shape.Line, EndLine: max(shape.Line, shape.EndLine)}
}
