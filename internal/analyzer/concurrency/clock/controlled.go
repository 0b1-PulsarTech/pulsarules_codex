package clock

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type (
	controlCall struct{ receiver, name string }

	controlSignals struct {
		imports []string
		calls   []controlCall
	}
)

func (call controlCall) matches(other syntax.Call) bool {
	return call.name == other.Name && strings.HasSuffix(other.Receiver, call.receiver)
}

func (signals controlSignals) runs(file *syntax.File) bool {
	hasImport := slices.ContainsFunc(file.Imports, func(imp syntax.Import) bool {
		return slices.ContainsFunc(signals.imports, func(lib string) bool {
			return strings.Contains(imp.Literal, lib)
		})
	})
	return hasImport || slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return slices.ContainsFunc(signals.calls, func(control controlCall) bool {
			return control.matches(call)
		})
	})
}
