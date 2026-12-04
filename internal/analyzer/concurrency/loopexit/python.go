package loopexit

import (
	"cmp"
	"math"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (analyzer *Analyzer) analyzePython(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(dartNeeds,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated || file.Language != language.Python {
				return nil
			}
			var findings []finding.Finding
			for _, call := range file.Calls {
				if message := pythonLeak(file, call); message != "" {
					findings = append(findings, analyzer.reporter.At(
						fc.Path, call.Line, message,
						"cancel or join it where its owner is disposed",
					))
				}
			}
			return findings
		})
}

func pythonLeak(file *syntax.File, call syntax.Call) string {
	switch {
	case call.Package == "asyncio" && (call.Name == "create_task" || call.Name == "ensure_future"):
		if call.IsStatement {
			return "asyncio task discards its handle, so it can never be cancelled or awaited"
		}
		handle := cmp.Or(call.Assign, call.Member)
		if handle != "" && !released(file, handle, ownerScope(file, call)) {
			return handle + " holds an asyncio task that is never awaited or cancelled"
		}
	case call.Package == "threading" && (call.Name == "Thread" || call.Name == "Timer"):
		handle := cmp.Or(call.Assign, call.Member)
		// A daemon thread is killed at interpreter exit, so its owner has nothing to join.
		if handle != "" && !call.IsDaemon && startsUnjoined(file, call, handle) {
			return handle + " holds a threading." + call.Name + " that is never joined or cancelled"
		}
	}
	return ""
}

func startsUnjoined(file *syntax.File, made syntax.Call, handle string) bool {
	inScope := ownerScope(file, made)
	started := slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return call.Name == "start" && call.Receiver == handle && inScope(call.Line)
	})
	return started && !released(file, handle, inScope)
}

func released(file *syntax.File, handle string, inScope func(int) bool) bool {
	if slices.ContainsFunc(file.Escapes, func(escape syntax.Escape) bool {
		return inScope(escape.Line) && escape.Name == handle
	}) {
		return true
	}
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		if !inScope(call.Line) {
			return false
		}
		if call.Receiver == handle && (call.Name == "join" || call.Name == "cancel") {
			return true
		}
		return slices.ContainsFunc(
			call.Args,
			func(arg syntax.Arg) bool { return arg.Text == handle },
		)
	})
}

func ownerScope(file *syntax.File, made syntax.Call) func(int) bool {
	scope := syntax.Span{Line: 0, EndLine: math.MaxInt}
	if idx := slices.IndexFunc(file.Functions, func(fn syntax.Function) bool {
		span := fn.Span()
		return made.Line >= span.Line && made.Line <= span.EndLine
	}); idx >= 0 && made.Member == "" {
		scope = file.Functions[idx].Span()
	}
	return func(line int) bool { return line >= scope.Line && line <= scope.EndLine }
}
