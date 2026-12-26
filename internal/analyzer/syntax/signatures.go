package syntax

type (
	Result struct{ Name, Type string }

	Rest struct {
		Name  string
		Line  int
		Reads []int
	}

	Signature struct {
		Name       string
		Line       int
		Results    []Result
		ParamTypes []ParamType
		Anonymous  bool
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
		// BindsThis is set when this inside the body is not the enclosing one.
		BindsThis bool
		TopLevel  bool
		// Private is set when the declaration itself says it, Python and Dart say it in the name.
		Private bool
		// Returns is the declared return type as written; Go keeps its own in Results.
		Returns string
	}

	ParamType struct {
		Name, Type string
		Optional   bool
	}
)

type TypeFlow struct {
	Func    string
	Line    int
	Port    bool
	Inputs  []TypeRef
	Outputs []TypeRef
	Builds  []TypeRef
}
