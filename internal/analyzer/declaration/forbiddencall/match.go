package forbiddencall

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func qualifierOf(call syntax.Call) string {
	return cmp.Or(call.Package, call.Receiver)
}

func calleeOf(call syntax.Call) string {
	if qualifier := qualifierOf(call); qualifier != "" {
		return qualifier + "." + call.Name
	}
	return call.Name
}

func isCalled(callee string, call syntax.Call, globals []string) bool {
	qualifier := qualifierOf(call)
	return callee == calleeOf(call) ||
		callee == qualifier ||
		(callee == call.Name && (qualifier == "" || slices.Contains(globals, qualifier)))
}
