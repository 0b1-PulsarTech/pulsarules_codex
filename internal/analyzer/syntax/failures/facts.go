package failures

type UseKind string

const (
	UseMember UseKind = "member"
	UseDeref  UseKind = "deref"
	UseIndex  UseKind = "index"
	UseGiven  UseKind = "given"
	UseStored UseKind = "stored"
	UseOther  UseKind = "other"
)

type Use struct {
	Line         int
	Kind         UseKind
	Given, Field string
	// Alias is the new name when the read only copies the value into it.
	Alias string
}

type EarlyUse struct {
	Line, Opened    int
	Value, Error    string
	Package, Name   string
	Receiver, Via   string
	Position, Count int
	Field           string
	Kind            UseKind
	Given           string
	ErrorTested     bool
}

type ReturnKind string

const (
	ReturnAbsent  ReturnKind = "absent"
	ReturnValue   ReturnKind = "value"
	ReturnError   ReturnKind = "error"
	ReturnCarried ReturnKind = "carried"
	ReturnCall    ReturnKind = "call"
)

type Outcome struct {
	Line   int
	Values []ReturnKind
}
