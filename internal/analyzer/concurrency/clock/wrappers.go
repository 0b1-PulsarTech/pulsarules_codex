package clock

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
)

type (
	wrapper struct {
		name      string
		waitLine  int
		literal   float64
		isLiteral bool
		factor    float64
	}

	usage struct {
		calls     int
		simulated int
		millis    float64
		browser   bool
	}
)

func innerNames(args []syntax.Arg) []string {
	var names []string
	for _, arg := range args {
		for _, inner := range arg.Inner {
			names = append(names, inner.Name)
			names = append(names, innerNames(inner.Args)...)
		}
	}
	return names
}

func (wrap wrapper) cost(call syntax.Call, gauge measure) float64 {
	if wrap.isLiteral {
		return wrap.literal
	}
	if len(call.Args) == 0 {
		return 0
	}
	if millis, ok := gauge.millis(call.Args[0]); ok {
		return millis
	}
	if call.Args[0].HasInt {
		return float64(call.Args[0].Int) * wrap.factor
	}
	return 0
}

func findWrappers(
	change pass.FileChange, gauge measure, words words,
) []wrapper {
	file := gauge.file
	var wrappers []wrapper
	for _, fn := range file.Functions {
		if fn.Name == "" || fn.Name == syntax.ClosureName || fn.Kind == syntax.FuncMethod ||
			fn.Statements > 1 || fn.Test || fn.Example {
			continue
		}
		var waits []syntax.Call
		var others []string
		for _, call := range file.Calls {
			if call.Line < fn.BodyStart || call.Line > fn.BodyEnd {
				continue
			}
			if _, ok := matchSleep(change, words, call); ok && !words.isYield(call) {
				waits = append(waits, call)
				continue
			}
			others = append(others, call.Name)
		}
		if len(waits) != 1 || slices.ContainsFunc(others, func(name string) bool {
			return !slices.Contains(innerNames(waits[0].Args), name)
		}) {
			continue
		}
		wrappers = append(wrappers, newWrapper(fn.Name, waits[0], words, gauge))
	}
	return wrappers
}

func wrapperAt(wrappers []wrapper, line int) (wrapper, bool) {
	idx := slices.IndexFunc(wrappers, func(wrap wrapper) bool { return wrap.waitLine == line })
	if idx < 0 {
		return wrapper{}, false
	}
	return wrappers[idx], true
}

func newWrapper(name string, wait syntax.Call, words words, gauge measure) wrapper {
	wrap := wrapper{name: name, waitLine: wait.Line, factor: duration.Bare(gauge.file.Language)}
	sleep, _ := matchSleep(pass.FileChange{IsTest: true}, words, wait)
	if sleep.arg >= len(wait.Args) {
		return wrap
	}
	waited := wait.Args[sleep.arg]
	wrap.literal, wrap.isLiteral = gauge.millis(waited)
	if waited.Unit > 0 {
		wrap.factor = waited.Unit
	}
	return wrap
}

func (analyzer *Analyzer) usageOf(
	ctx *pass.Context, def *syntax.File, wrap wrapper,
) usage {
	var family []*syntax.File
	var paths []string
	for file := range ctx.RepoUnits(syntax.CapCalls | syntax.CapImports) {
		if sameFamily(file.Language, def.Language) {
			family = append(family, file)
			paths = append(paths, file.Path)
		}
	}
	refs := newReferrer(ctx, def.Language, paths)
	var spent usage
	for _, file := range family {
		vocab, ok := vocabulary(file.Language)
		if !ok || vocab.control.runs(file) {
			continue
		}
		gauge := measure{ctx: ctx, file: file}
		before := spent.calls
		var served latencyLines
		if ctx.TestClassifier.IsTest(file.Path) {
			served = latency(file)
		}
		for _, call := range file.Calls {
			if !refs.refersTo(file, call, def, wrap.name) {
				continue
			}
			if served[call.Line] {
				spent.simulated++
				continue
			}
			spent.calls++
			spent.millis += wrap.cost(call, gauge)
		}
		spent.browser = spent.browser || (spent.calls > before && vocab.isBrowser(file))
	}
	return spent
}
