package baseline

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Units func(file string) (*syntax.File, bool)

type scope struct {
	name string
	// isOnBothSides is false for a function that one of the two trees does not have.
	isOnBothSides bool
}

func scopeOf(hit finding.Finding, own Units, otherFile string, other Units) scope {
	// A measured finding already names what it measures.
	if hit.Size.Of != "" || hit.Line <= 0 {
		return scope{}
	}
	unit, isRead := own.read(hit.File)
	if !isRead {
		return scope{}
	}
	name := namedAround(unit, hit.Line)
	peer, isRead := other.read(otherFile)
	return scope{name: name, isOnBothSides: isRead && slices.ContainsFunc(
		peer.Functions, func(fn syntax.Function) bool { return fn.QualifiedName() == name },
	)}
}

func namedAround(unit *syntax.File, line int) string {
	name := ""
	// Functions are listed as they open, so the last one around the line is the innermost.
	for _, fn := range unit.Functions {
		if fn.Line <= line && line <= fn.BodyEnd && !isUnnamed(fn) {
			name = fn.QualifiedName()
		}
	}
	return name
}

func isUnnamed(fn syntax.Function) bool {
	return fn.Kind == syntax.FuncClosure &&
		(fn.Name == syntax.ClosureName || fn.Name == syntax.LambdaName)
}

func (units Units) read(file string) (*syntax.File, bool) {
	if units == nil {
		return nil, false
	}
	return units(file)
}

func (old scope) is(now scope) bool { return old.name == now.name }

func (old scope) became(now scope) bool {
	// A renamed, extracted or inlined function is missing on one side.
	return old.name == "" || now.name == "" || !old.isOnBothSides || !now.isOnBothSides
}
