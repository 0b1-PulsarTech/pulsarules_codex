package subscription

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func ctxEnds(file *syntax.File, span syntax.Span, subscribe syntax.Call, words words) bool {
	if len(subscribe.Args) == 0 {
		return false
	}
	ctxName := subscribe.Args[0].Text
	if ctxName == "t.Context()" {
		return true
	}
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		names := slices.Concat(call.Targets, []string{call.Assign})
		isInside := call.Line >= span.Line && call.Line <= span.EndLine
		if !isInside || !slices.Contains(names, ctxName) {
			return false
		}
		if call.Receiver == "t" && call.Name == "Context" {
			return true
		}
		isDerive := call.Receiver == "context" && strings.HasPrefix(call.Name, "With")
		return isDerive && released(file, span, cancelNames(call), words)
	})
}

func cancelNames(call syntax.Call) []string {
	if len(call.Targets) < 2 {
		return nil
	}
	return call.Targets[1:]
}
