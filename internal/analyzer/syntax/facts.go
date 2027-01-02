package syntax

import (
	"slices"
	"strings"
)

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

type StatementKind string

const StmtCreateTable StatementKind = "CREATE TABLE"

type (
	Statement struct {
		Kind         StatementKind
		Table, Query string
		Line         int
	}

	Block struct{ Line, Depth int }

	DeferredCommit struct {
		Line int
		// The commit is chosen by a finisher that takes the error itself.
		PassesError bool
	}

	ErrorText struct {
		Line   int
		Source string
		Caught bool
		Text   string
	}

	Else struct {
		Line      int
		AfterExit bool
		Exit      Exit
	}

	Waiver struct {
		Line, EndLine int
		Rules         []string
	}

	IfTree struct {
		Line         int
		NestedDepths []int
		ElseArms     int
	}

	Exit struct {
		Line  int
		Kind  ExitKind
		Token string
	}

	Param struct {
		Name   string
		Line   int
		Named  bool
		Branch bool
		Pos    int
	}

	Comment struct {
		Line, EndLine, Start, End int
		Text                      string
		Kind                      CommentKind
		Own, Directive            bool
	}
)

func (file *File) IsWaived(line int, rule string) bool {
	return slices.ContainsFunc(file.Waivers, func(waiver Waiver) bool {
		return waiver.Line <= line && line <= waiver.EndLine && slices.Contains(waiver.Rules, rule)
	})
}

func InBinDir(path string) bool {
	dirs := strings.Split(strings.ReplaceAll(path, `\`, "/"), "/")
	return slices.Contains(dirs[:len(dirs)-1], "bin")
}

type (
	ComparedField struct{ Root, Field string }

	Comparison struct {
		Line     int
		Op       string
		Operands []ComparedField
	}
)

type Binding struct {
	Name string
	// Member marks a binding of an attribute of the class, not of a plain name.
	Member bool
}

type ThrowKind string

const (
	ThrowRaise     ThrowKind = "throw"
	ThrowRethrow   ThrowKind = "rethrow"
	ThrowFramework ThrowKind = "framework"
	ThrowPanic     ThrowKind = "panic"
)

type SwallowKind string

const (
	SwallowEmpty   SwallowKind = "empty"
	SwallowDefault SwallowKind = "default"
)

type (
	Throw struct {
		Line       int
		Kind       ThrowKind
		Type       string
		Grade      ThrowGrade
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

	Swallow struct {
		Line, EndLine int
		// No type means the handler takes every error.
		Types []string
		Kind  SwallowKind
	}

	Setting struct {
		Line       int
		Key, Value string
		// Owner is the object of a Python member; Beside holds every key of a Go literal.
		Owner, Beside string
	}

	NilGuard struct {
		Line            int
		Operand, Method string
	}

	NullResult struct{ Line int }

	Class struct {
		Name   string
		Supers []string
		// Inherits marks a class whose unqualified calls may reach an inherited member.
		Inherits bool
	}
)
