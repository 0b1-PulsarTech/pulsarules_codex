package syntax

type ShapeKind string

const (
	ShapeStruct    ShapeKind = "struct"
	ShapeClass     ShapeKind = "class"
	ShapeInterface ShapeKind = "interface"
	ShapeRecord    ShapeKind = "record"
)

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
}

func (shape Shape) Span() Span {
	return Span{Line: shape.Line, EndLine: max(shape.Line, shape.EndLine)}
}
