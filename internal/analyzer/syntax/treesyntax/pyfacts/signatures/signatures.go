package signatures

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

func Collect(_ *ts.Node, _ *ts.Language, _ []byte, _ []syntax.Function) []syntax.Signature {
	return nil
}
