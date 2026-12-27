package syntax

type (
	Call struct {
		Line, EndLine int
		Package, Name string
		// Via is the dotted path of a call made on the result of another call.
		Receiver, Via string
		Local         string
		Assign        string
		Member        string
		IsStatement   bool
		IsDaemon      bool
		IsReturned    bool // Go handlers are known by their signature, so Go leaves this unset.
		// Only Go has defer.
		DeferredInLoop bool
		Compared       bool
		Targets        []string
		Keys           []string
		Chain          []string
		Args           []Arg
	}

	Escape struct {
		Line int
		Name string
	}

	Arg struct {
		Text, Ident, Str string
		Key              string
		// A text argument carries its literal edges around interpolations for message shape.
		Lead, Trail string
		IsText      bool
		// Interpolated marks a text built from values: a template, a format call or a join.
		Interpolated   bool
		Idents         []string
		Strs           []string
		Inner          []Call
		Int            int
		HasInt, HasStr bool
		Bool           bool
		Millis, Unit   float64
		HasMillis      bool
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

	Declaration struct {
		Name, Kind, Type, Init string
		Ctor                   string
		Line                   int
		Private                bool
		Owners                 []string
		Exempt, Assertion      string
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
		Reused           []ScopeName
	}

	ScopeName struct {
		Name      string
		Line, Seq int
		Signature bool
		Builtin   bool
		// A function literal's parameter shadows nothing, but inner names can shadow it.
		LiteralParam bool
		SelfCopy     bool
	}
)

type TypeEscapeKind string

const (
	EscapeUntyped TypeEscapeKind = "untyped"
	EscapeCast    TypeEscapeKind = "cast"
)

type TypeEscape struct {
	Line    int
	Kind    TypeEscapeKind
	Text    string
	Operand string
	Guard   CastGuard
}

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
type Container string

const (
	ContainerMap     Container = "map"
	ContainerSet     Container = "set"
	ContainerHashMap Container = "hash-map"
	ContainerHashSet Container = "hash-set"
)

type LeakKind string

const (
	LeakNone   LeakKind = ""
	LeakReturn LeakKind = "return"
	LeakWrite  LeakKind = "write"
	LeakJoin   LeakKind = "join"
)

type (
	LoopAppend struct {
		Target     string
		Line       int
		Sorted     bool
		Leak       LeakKind
		LeakLine   int
		LeakDetail string
	}

	UnorderedLoop struct {
		Line, EndLine int
		Func          string
		Ranged        string
		Container     Container
		Appends       []LoopAppend
	}
)

type LifetimeKind string

const (
	LifetimeTickerLoop    LifetimeKind = "ticker-loop"
	LifetimeDoneGoroutine LifetimeKind = "done-goroutine"
)

type Lifetime struct {
	Line    int
	Kind    LifetimeKind
	Bounded bool
}

type CastGuard string

const (
	GuardNone       CastGuard = ""
	GuardMembership CastGuard = "membership"
	GuardEarlyExit  CastGuard = "early-exit"
	GuardEnclosing  CastGuard = "enclosing"
)
