package fingerprint

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

func Annotate(_ *token.FileSet, _ *ast.File, _ []syntax.Function) {}
