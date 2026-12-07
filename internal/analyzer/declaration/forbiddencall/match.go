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

func isCalled(callee string, call syntax.Call) bool {
	qualifier := qualifierOf(call)
	globals := []string{"", "window", "globalThis", "self"}
	return callee == calleeOf(call) ||
		callee == qualifier ||
		(callee == call.Name && slices.Contains(globals, qualifier))
}
