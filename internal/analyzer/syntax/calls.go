package syntax

type (
	Call struct {
		Line, EndLine int
		Package, Name string
		Receiver      string
		Assign        string
		Member        string
		IsStatement   bool
		IsDaemon      bool
		Compared      bool
		Targets       []string
		Keys          []string
		Chain         []string
		Args          []Arg
	}

	Escape struct {
		Line int
		Name string
	}

	Arg struct {
		Text, Ident, Str string
		Key              string
		Idents           []string
		Strs             []string
		Inner            []Call
		Int              int
		HasInt, HasStr   bool
		Bool             bool
		Millis, Unit     float64
		HasMillis        bool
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

	ComparedField struct{ Root, Field string }

	Comparison struct {
		Line     int
		Op       string
		Operands []ComparedField
	}

	Declaration struct {
		Name, Kind, Type, Init string
		Ctor                   string
		Line                   int
		Private                bool
		Owners                 []string
	}

	Constant struct {
		Name, Value string
		Alias       string
		Millis      float64
		HasMillis   bool
		Exported    bool
	}

	Scope struct {
		ID, Parent, Line int
		Names            []ScopeName
	}

	ScopeName struct {
		Name      string
		Line, Seq int
	}
)

type SelectGuard string

const (
	SendBare        SelectGuard = ""
	SendWithDefault SelectGuard = "default"
	SendInSelect    SelectGuard = "select"
)

type Send struct {
	Line        int
	Channel     string
	Guard       SelectGuard
	LoopRanged  string
	LoopBinding []string
}
