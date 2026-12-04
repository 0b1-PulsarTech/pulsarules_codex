package calls

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

type Facts struct {
	Calls  []syntax.Call
	Refs   []syntax.Ref
	Fields []syntax.Field
}

func Collect(_ *token.FileSet, _ *ast.File) Facts { return Facts{} }
