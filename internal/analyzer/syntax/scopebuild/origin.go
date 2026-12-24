package scopebuild

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (builder *Builder) DeclareSignature(name string, line int) {
	builder.declare(syntax.ScopeName{Name: name, Line: line, Signature: true})
}

func (builder *Builder) DeclareLiteralParam(name string, line int) {
	builder.declare(syntax.ScopeName{Name: name, Line: line, LiteralParam: true})
}

func (builder *Builder) DeclareSelfCopy(name string, line int) {
	builder.declare(syntax.ScopeName{Name: name, Line: line, SelfCopy: true})
}

func (builder *Builder) DeclareBuiltin(name string, line int) {
	builder.declare(syntax.ScopeName{Name: name, Line: line, Builtin: true})
}

func recordReuse(scope *syntax.Scope, held syntax.ScopeName, line int) {
	if !held.Signature {
		return
	}
	isRecorded := func(prior syntax.ScopeName) bool { return prior.Name == held.Name }
	if slices.ContainsFunc(scope.Reused, isRecorded) {
		return
	}
	scope.Reused = append(
		scope.Reused,
		syntax.ScopeName{Name: held.Name, Line: line, Seq: held.Seq},
	)
}
