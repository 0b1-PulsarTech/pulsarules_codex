package syntax

import (
	"context"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type FunctionKind string

const (
	FuncFunction    FunctionKind = "function"
	FuncMethod      FunctionKind = "method"
	FuncConstructor FunctionKind = "constructor"
	FuncAccessor    FunctionKind = "accessor"
	FuncClosure     FunctionKind = "closure"
)

type NameKind string

const (
	NameFunction       NameKind = "function"
	NameMethod         NameKind = "method"
	NameType           NameKind = "type"
	NameConstant       NameKind = "constant"
	NameVariable       NameKind = "variable"
	NameField          NameKind = "field"
	NameTypeParam      NameKind = "type parameter"
	NamePackage        NameKind = "package"
	NameLabel          NameKind = "label"
	NameReceiver       NameKind = "receiver"
	NameLoopVariable   NameKind = "loop variable"
	NameParameter      NameKind = "parameter"
	NameResult         NameKind = "result"
	NameSwitchBinding  NameKind = "type switch binding"
	NameImportAlias    NameKind = "import alias"
	NameCatchParameter NameKind = "catch parameter"
	NameEnumValue      NameKind = "enum value"
)

type DocKind string

const (
	DocFunction    DocKind = "function"
	DocType        DocKind = "type"
	DocMethod      DocKind = "method"
	DocConstructor DocKind = "constructor"
	DocField       DocKind = "field"
	DocVariable    DocKind = "variable"
)

type File struct {
	Path, ParseError string
	Package          string
	Language         language.ID
	Front            string
	Caps             Caps
	Partial          []Span
	Comments         []Comment
	Functions        []Function
	Closures         []Function
	Blocks           []Block
	Imports          []Import
	ImportGroups     []string
	Names            []Name
	DocSites         []DocSite
	Elses            []Else
	Numbers          []Number
	Throws           []Throw
	Catches          []Catch
	Matchers         []Matcher
	NullResults      []NullResult
	Classes          []Class
	Exports          []Import
	Signatures       []Signature
	Calls            []Call
	Constructions    []Call
	Escapes          []Escape
	Sends            []Send
	Refs             []Ref
	Fields           []Field
	Comparisons      []Comparison
	Declarations     []Declaration
	Scopes           []Scope
	Constants        []Constant
	Shapes           []Shape
	PackagePath      string
	TypeFlows        []TypeFlow
	UnorderedLoops   []UnorderedLoop
	TypeEscapes      []TypeEscape
	Lifetimes        []Lifetime
	WithoutLogic     bool
	Entry            bool
	BuildIgnored     bool
}

type Block struct{ Line, Depth int }

type Else struct {
	Line      int
	AfterExit bool
	Exit      Exit
}

type Number struct {
	Value, Attr, Func string
	Line              int
}

type Import struct {
	Literal, Prefer           string
	Line, Group               int
	Upward, Foreign, TypeOnly bool
}

type Name struct {
	Name                    string
	Kind                    NameKind
	Line                    int
	Exported, Exempt        bool
	TypeDerived             bool
	Judged, Sibling         bool
	Interface, Alias, Local bool
	Constraint              bool
	Embeds                  string
}

type DocSite struct {
	Symbol                 string
	Kind                   DocKind
	Line                   int
	Exempt, MixedDirective bool
}

type ThrowKind string

const (
	ThrowRaise     ThrowKind = "throw"
	ThrowRethrow   ThrowKind = "rethrow"
	ThrowFramework ThrowKind = "framework"
	ThrowPanic     ThrowKind = "panic"
)

type (
	Throw struct {
		Line       int
		Kind       ThrowKind
		Type       string
		Sanctioned bool
		Chained    bool
	}

	Catch struct {
		Line int
		Type string
	}

	Matcher struct {
		Line int
		Name string
	}

	NullResult struct{ Line int }

	Class struct {
		Name   string
		Supers []string
	}
)

type Source struct {
	Path    string
	IsTest  bool
	Content []byte
}

type Provider interface {
	Languages() []language.ID
	Summarize(ctx context.Context, corpus Corpus) (map[string]*File, error)
}
