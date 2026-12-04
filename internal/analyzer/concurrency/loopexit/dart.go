package loopexit

import (
	"math"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const dartNeeds = syntax.CapCalls | syntax.CapFields | syntax.CapFunctions

func (analyzer *Analyzer) analyzeDart(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(dartNeeds,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated || file.Language != language.Dart {
				return nil
			}
			var findings []finding.Finding
			for _, call := range file.Calls {
				if !startsHandle(call) || call.Assign == "" || isReleased(file, call) {
					continue
				}
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					call.Line,
					call.Assign+" holds a "+handleKind(call)+" that is never cancelled",
					"cancel it where its owner is disposed, or keep it in a collection that is",
				))
			}
			return findings
		})
}

func startsHandle(call syntax.Call) bool {
	return call.Name == "listen" || (call.Receiver == "Timer" && call.Name == "periodic")
}

func handleKind(call syntax.Call) string {
	if call.Name == "listen" {
		return "StreamSubscription"
	}
	return "periodic Timer"
}

func isReleased(file *syntax.File, started syntax.Call) bool {
	handle := started.Assign
	scope := syntax.Span{Line: 0, EndLine: math.MaxInt}
	isField := slices.ContainsFunc(file.Fields, func(field syntax.Field) bool {
		return field.Name == handle
	})
	if idx := slices.IndexFunc(file.Functions, func(fn syntax.Function) bool {
		span := fn.Span()
		return started.Line >= span.Line && started.Line <= span.EndLine
	}); idx >= 0 && !isField {
		scope = file.Functions[idx].Span()
	}
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		if call.Line < scope.Line || call.Line > scope.EndLine {
			return false
		}
		if call.Name == "cancel" && strings.TrimPrefix(call.Receiver, "this.") == handle {
			return true
		}
		return slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
			return arg.Text == handle || arg.Text == handle+".cancel"
		})
	})
}
