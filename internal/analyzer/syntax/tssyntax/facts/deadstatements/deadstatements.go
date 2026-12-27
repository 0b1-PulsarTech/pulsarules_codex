package deadstatements

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func Leaving(kind ast.Kind) (syntax.ExitKind, string) {
	switch kind {
	case ast.KindReturnStatement:
		return syntax.ExitReturn, "return"
	case ast.KindThrowStatement:
		return syntax.ExitPanic, "throw"
	case ast.KindBreakStatement:
		return syntax.ExitBranch, "break"
	case ast.KindContinueStatement:
		return syntax.ExitBranch, "continue"
	}
	return syntax.ExitNone, ""
}
