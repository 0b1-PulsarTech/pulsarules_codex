package syntax

type (
	Call struct {
		Line, EndLine int
		Package, Name string
		Receiver      string
		Assign        string
		Args          []Arg
	}

	Arg struct {
		Text, Ident, Str string
		Idents           []string
		Inner            []Call
		Int              int
		HasInt, HasStr   bool
	}

	Ref struct {
		Line          int
		Package, Name string
		Produced      bool
	}

	Field struct {
		Name string
		Line int
		Type string
	}
)
