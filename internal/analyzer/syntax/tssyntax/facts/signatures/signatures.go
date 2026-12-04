package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

func Collect(_ *ast.SourceFile, _ string, _ []syntax.Function) []syntax.Signature {
	return nil
}
