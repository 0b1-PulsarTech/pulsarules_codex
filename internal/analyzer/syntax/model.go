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
	Escapes          []Escape
	Sends            []Send
	Refs             []Ref
	Fields           []Field
	WithoutLogic     bool
}

type Function struct {
	Name                     string
	Kind                     FunctionKind
	Line, BodyStart, BodyEnd int
	Params                   int
	Flags                    []Param
	Complexity               int
	TestContainer, Nested    bool
	Results                  []Result
	Rest                     Rest
	FirstStatement           int
	Test, Example            bool
	Fingerprint              string
	Statements               int
}

type Block struct{ Line, Depth int }

type Else struct {
	Line      int
	AfterExit bool
	Exit      Exit
}

type Number struct {
	Value string
	Attr  string
	Func  string
	Line  int
}

type Import struct {
	Literal, Prefer string
	Line, Group     int
	Upward, Foreign bool
}

type Name struct {
	Name             string
	Kind             NameKind
	Line             int
	Exported, Exempt bool
	TypeDerived      bool
	Judged, Sibling  bool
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
)

type (
	Throw struct {
		Line int
		Kind ThrowKind
		Type string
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
