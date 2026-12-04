package loopexit

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (analyzer *Analyzer) analyzeScript(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(dartNeeds,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated || !isScript(file.Language) {
				return nil
			}
			var findings []finding.Finding
			for _, call := range file.Calls {
				if message := scriptLeak(file, call); message != "" {
					findings = append(findings, analyzer.reporter.At(
						fc.Path, call.Line, message,
						"clear or remove it where its owner is disposed",
					))
				}
			}
			return findings
		})
}

func isScript(id language.ID) bool {
	return id == language.TypeScript || id == language.JavaScript || id == language.Svelte
}

func scriptLeak(file *syntax.File, call syntax.Call) string {
	switch {
	case call.Name == "setInterval" && isGlobalReceiver(call.Receiver):
		handle := cmp.Or(call.Assign, call.Member)
		if handle == "" && call.IsStatement {
			return "setInterval discards its handle, so the timer can never be cleared"
		}
		if handle != "" && !intervalCleared(file, call, handle) {
			return handle + " holds a setInterval timer that is never cleared"
		}
	case call.Name == "addEventListener" && len(call.Args) >= 2 && call.Args[0].HasStr &&
		outlivesOwner(call.Receiver):
		return listenerLeak(file, call)
	}
	return ""
}

func isGlobalReceiver(receiver string) bool {
	return slices.Contains([]string{"", "window", "globalThis", "self"}, receiver)
}

func outlivesOwner(receiver string) bool {
	// A listener on an element or signal the owner holds dies with it; only a page-wide target stays.
	root, _, _ := strings.Cut(receiver, ".")
	return slices.Contains(
		[]string{"", "window", "document", "globalThis", "self", "navigator", "screen"}, root,
	)
}

func intervalCleared(file *syntax.File, started syntax.Call, handle string) bool {
	scope := syntax.Span{Line: 0, EndLine: math.MaxInt}
	if idx := slices.IndexFunc(file.Functions, func(fn syntax.Function) bool {
		span := fn.Span()
		return started.Line >= span.Line && started.Line <= span.EndLine
	}); idx >= 0 && started.Member == "" {
		scope = file.Functions[idx].Span()
	}
	inScope := func(line int) bool { return line >= scope.Line && line <= scope.EndLine }
	if slices.ContainsFunc(file.Escapes, func(escape syntax.Escape) bool {
		return inScope(escape.Line) && escape.Name == handle
	}) {
		return true
	}
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return call.Name == "clearInterval" && inScope(call.Line) && len(call.Args) > 0 &&
			(call.Args[0].Text == handle || slices.Contains(call.Args[0].Idents, handle))
	})
}

func listenerLeak(file *syntax.File, added syntax.Call) string {
	event, handler := added.Args[0].Str, added.Args[1].Text
	if len(added.Args) > 2 && selfRemoving(added.Args[2].Text) {
		return ""
	}
	if isInlineHandler(handler) {
		return event + " listener on " + cmp.Or(added.Receiver, "the global scope") +
			" is an inline function that can never be removed"
	}
	if slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return call.Name == "removeEventListener" && call.Receiver == added.Receiver &&
			len(call.Args) >= 2 && call.Args[0].Str == event && call.Args[1].Text == handler
	}) {
		return ""
	}
	return event + " listener " + handler + " on " + cmp.Or(added.Receiver, "the global scope") +
		" is never removed"
}

func selfRemoving(options string) bool {
	return strings.Contains(options, "once") || strings.Contains(options, "signal")
}

func isInlineHandler(text string) bool {
	return strings.Contains(text, "=>") || strings.HasPrefix(text, "function") ||
		strings.HasPrefix(text, "async") || strings.Contains(text, ".bind(")
}
