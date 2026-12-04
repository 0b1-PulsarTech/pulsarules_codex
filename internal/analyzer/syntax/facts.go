package syntax

type ExitKind string

const (
	ExitNone   ExitKind = ""
	ExitReturn ExitKind = "return"
	ExitPanic  ExitKind = "panic"
	ExitLoop   ExitKind = "loop"
	ExitBranch ExitKind = "branch"
)

type CommentKind string

const (
	CommentLine  CommentKind = "line"
	CommentBlock CommentKind = "block"
)

type (
	Exit struct {
		Line  int
		Kind  ExitKind
		Token string
	}

	Param struct {
		Name  string
		Line  int
		Named bool
	}

	Comment struct {
		Line, EndLine, Start, End int
		Text                      string
		Kind                      CommentKind
		Own, Directive            bool
	}
)
