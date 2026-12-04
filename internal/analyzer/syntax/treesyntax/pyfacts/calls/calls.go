package calls

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = 0

type Facts struct {
	Calls  []syntax.Call
	Refs   []syntax.Ref
	Fields []syntax.Field
}

func Collect(_ *ts.Node, _ *ts.Language, _ []byte) Facts { return Facts{} }
