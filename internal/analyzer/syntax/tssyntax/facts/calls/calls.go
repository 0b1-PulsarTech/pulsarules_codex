package calls

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

type Facts struct {
	Calls  []syntax.Call
	Refs   []syntax.Ref
	Fields []syntax.Field
}

func Collect(_ *ast.SourceFile, _ string) Facts { return Facts{} }
