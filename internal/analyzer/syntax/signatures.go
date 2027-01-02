package syntax

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

type FunctionKind string

const (
	FuncFunction    FunctionKind = "function"
	FuncMethod      FunctionKind = "method"
	FuncConstructor FunctionKind = "constructor"
	FuncAccessor    FunctionKind = "accessor"
	FuncClosure     FunctionKind = "closure"
)

const (
	// ClosureName is the name a reader gives to an anonymous closure.
	ClosureName = "closure"
	// LambdaName is the name a reader gives to an anonymous lambda.
	LambdaName = "lambda"
)

type (
	Result struct{ Name, Type string }

	Rest struct {
		Name  string
		Line  int
		Reads []int
	}

	Signature struct {
		Name          string
		Line, EndLine int
		Results       []Result
		ParamTypes    []ParamType
		Anonymous     bool
		// Owner and Returns are set on File.Contracts only.
		Owner, Returns string
	}

	Function struct {
		Name                     string
		Kind                     FunctionKind
		Line, BodyStart, BodyEnd int
		Params                   int
		// NamedOnly counts the Params a caller can only pass by name.
		NamedOnly             int
		Flags                 []Param
		Complexity            int
		TestContainer, Nested bool
		Results               []Result
		Rest                  Rest
		FirstStatement        int
		Test, Example         bool
		Fingerprint           string
		Statements            int
		ParamDefaults         []string
		ParamTypes            []ParamType
		Anonymous             bool
		Override              bool
		// Async is set when the caller has something to await; generators are not.
		Async bool
		Class string
		// PointerReceiver is set on a Go method declared on a pointer.
		PointerReceiver bool
		// BindsThis is set when this inside the body is not the enclosing one.
		BindsThis bool
		TopLevel  bool
		// Private is set when the declaration itself says it, Python and Dart say it in the name.
		Private bool
		// Returns is the declared return type as written; Go keeps its own in Results.
		Returns string
		// Outcomes is filled for a function with two or more results.
		Outcomes []failures.Outcome
	}

	ParamType struct {
		Name, Type string
		Optional   bool
	}
)

type PartKind string

const (
	PartName    PartKind = "name"
	PartLiteral PartKind = "literal"
	PartMember  PartKind = "member"
	PartIndex   PartKind = "index"
	PartCall    PartKind = "call"
	PartChoice  PartKind = "choice"
	PartWrap    PartKind = "wrap"
	PartAssign  PartKind = "assign"
	PartStep    PartKind = "step"
	PartSend    PartKind = "send"
	// PartFixed is a spread, a function, a yield or a bare tuple: no conditional can hold it.
	PartFixed PartKind = "fixed"
	PartOther PartKind = "other"
)

type (
	Part struct {
		Kind PartKind
		// Name is the member, the operator or the argument label the part adds to its own parts.
		Name string
		// Text is the source joined into one line; the spaces inside a line stay.
		Text  string
		Parts []Part
	}

	Twin struct {
		Line, ElseLine int
		// Init is what a Go if runs before its condition.
		Init       string
		Condition  Part
		Then, Else []Part
		// Binds holds the names only the if itself can see.
		Binds []string
		// Types holds the written type of each local of the function, empty when unwritten.
		Types map[string]string
		// Leave is the exit that ends the if with nothing left to run.
		Leave ExitKind
	}
)

func OneLine(text string) string {
	text = strings.TrimSpace(text)
	// A string, a continued line, a comment or a body means something else with its lines joined.
	isBound := func(mark string) bool { return strings.Contains(text, mark) }
	marks := []string{"`", `"""`, "'''", "\\\n", "\\\r\n", "//", "/*", "#", "{"}
	if strings.Contains(text, "\n") && slices.ContainsFunc(marks, isBound) {
		return text
	}
	var lines []string
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, " ")
}

type TypeFlow struct {
	Func    string
	Line    int
	Port    bool
	Inputs  []TypeRef
	Outputs []TypeRef
	Builds  []TypeRef
}

func (fn Function) QualifiedName() string {
	if fn.Class == "" {
		return fn.Name
	}
	return fn.Class + "." + fn.Name
}

func (sign Signature) QualifiedName() string { return sign.Owner + "." + sign.Name }

func contractFilter() factFilter {
	return spanFilter(
		func(file *File) *[]Signature { return &file.Contracts },
		func(item Signature) Span { return Span{Line: item.Line, EndLine: item.EndLine} },
	)
}

type LockedCall struct {
	Line             int
	Receiver, Method string
	// Lock is the held lock as written.
	Lock string
}
