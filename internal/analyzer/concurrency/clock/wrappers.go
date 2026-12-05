package clock

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
		calls   int
		millis  float64
		browser bool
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
	if value, ok := parseNumber(call.Args[0].Text); ok {
		return value * wrap.factor
	}
	return 0
}

func findWrappers(
	change pass.FileChange, gauge measure, words words,
) []wrapper {
	file := gauge.file
	var wrappers []wrapper
	for _, fn := range file.Functions {
		if fn.Name == "" || fn.Name == "closure" || fn.Kind == syntax.FuncMethod ||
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
	wrap := wrapper{name: name, waitLine: wait.Line, factor: words.style.bareFactor()}
	sleep, _ := matchSleep(pass.FileChange{IsTest: true}, words, wait)
	if sleep.arg >= len(wait.Args) {
		return wrap
	}
	wrap.literal, wrap.isLiteral = gauge.millis(wait.Args[sleep.arg])
	wrap.factor = words.style.wrapperFactor(wait.Args[sleep.arg].Text)
	return wrap
}

func (analyzer *Analyzer) usageOf(
	ctx *pass.Context, def *syntax.File, wrap wrapper, words words,
) usage {
	var spent usage
	for file := range ctx.RepoUnits(syntax.CapCalls | syntax.CapImports) {
		vocab, ok := vocabulary(file.Language)
		if !ok || family(file.Language) != family(def.Language) {
			continue
		}
		bubbles := bubbleSpans(file, vocab)
		gauge := measure{style: words.style, ctx: ctx, file: file}
		before := spent.calls
		for _, call := range file.Calls {
			if !refersTo(file, call, def, wrap.name) || insideBubble(bubbles, call.Line) {
				continue
			}
			spent.calls++
			spent.millis += wrap.cost(call, gauge)
		}
		spent.browser = spent.browser || (spent.calls > before && vocab.isBrowser(file))
	}
	return spent
}

func family(lang language.ID) language.ID {
	if lang == language.JavaScript || lang == language.Svelte {
		return language.TypeScript
	}
	return lang
}

func refersTo(file *syntax.File, call syntax.Call, def *syntax.File, name string) bool {
	if call.Name != name {
		return false
	}
	if def.Language == language.Go {
		return call.Package == "" && call.Receiver == "" &&
			path.Dir(file.Path) == path.Dir(def.Path) && file.Package == def.Package
	}
	if call.Package == "" {
		return call.Receiver == "" && file.Path == def.Path
	}
	// The IR resolves an imported call to its import literal, so match it by file stem.
	stem := strings.TrimSuffix(path.Base(def.Path), path.Ext(def.Path))
	base := path.Base(strings.Trim(call.Package, "'\""))
	dotted := base[strings.LastIndex(base, ".")+1:]
	return strings.TrimSuffix(base, path.Ext(base)) == stem || dotted == stem
}
