package syntax

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

type ThrowGrade string

const (
	ThrowSpecific ThrowGrade = "specific"
	ThrowGeneric  ThrowGrade = "generic"
	ThrowFault    ThrowGrade = "fault"
)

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
	Private  bool
	Tags     []string
	Kind     TypeKind
	Refs     []TypeRef
}

func (shape Shape) Span() Span {
	return Span{Line: shape.Line, EndLine: max(shape.Line, shape.EndLine)}
}

type MarkupKind string

const (
	MarkupElement MarkupKind = "element"
	MarkupStyle   MarkupKind = "style"
)

type MarkupAttr = sfc.Attribute

type MarkupNode struct {
	Kind  MarkupKind
	Name  string
	Value string
	Line  int
	Attrs []MarkupAttr
}

type SelfPair struct {
	Line  int
	Op    string
	Text  string
	Plain bool
}

type DeadStatement struct {
	Line int
	Exit Exit
}

type Hold struct {
	Line          int
	Package, Name string
	Receiver, Via string
	Handle        string
	Uses          []string
	Given         []string
}

func (call Call) CalleePath() string {
	switch {
	// A callee with no name gives no path, and no rule can judge it.
	case call.Name == "":
		return ""
	case call.Package != "":
		return call.Package + "." + call.Name
	case call.Receiver != "":
		return call.Receiver + "." + call.Name
	case call.Via != "":
		return call.Via
	}
	return call.Name
}

func markupFilters() []factFilter {
	return []factFilter{
		lineFilter(
			func(file *File) *[]MarkupNode { return &file.Markup },
			func(item MarkupNode) int { return item.Line },
		),
		spanFilter(
			func(file *File) *[]Swallow { return &file.Swallows },
			func(item Swallow) Span { return Span{Line: item.Line, EndLine: item.EndLine} },
		),
		lineFilter(
			func(file *File) *[]Setting { return &file.Settings },
			func(item Setting) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]NilGuard { return &file.NilGuards },
			func(item NilGuard) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]SelfPair { return &file.SelfPairs },
			func(item SelfPair) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]DeadStatement { return &file.DeadStatements },
			func(item DeadStatement) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]LockedCall { return &file.LockedCalls },
			func(item LockedCall) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Hold { return &file.Holds },
			func(item Hold) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]failures.EarlyUse { return &file.EarlyUses },
			func(item failures.EarlyUse) int { return item.Line },
		),
		spanFilter(
			func(file *File) *[]Twin { return &file.Twins },
			func(item Twin) Span { return Span{Line: item.Line, EndLine: item.ElseLine} },
		),
	}
}
