package subscription

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type leakedHandle struct {
	line           int
	callee, handle string
}

func leaks(file *syntax.File, words words) []leakedHandle {
	var found []leakedHandle
	seen := map[leakedHandle]bool{}
	for _, call := range file.Calls {
		if !slices.Contains(words.subscribes, call.Name) {
			continue
		}
		handles := boundHandles(call, words)
		fn, inside := enclosing(file, call.Line)
		if len(handles) == 0 || !inside || released(file, fn.Span(), handles, words) ||
			ctxEnds(file, fn.Span(), call, words) {
			continue
		}
		leak := leakedHandle{line: call.Line, callee: call.Name, handle: handles[0]}
		if !seen[leak] {
			seen[leak] = true
			found = append(found, leak)
		}
	}
	return found
}

func boundHandles(call syntax.Call, words words) []string {
	candidates := call.Targets
	if call.Assign != "" {
		candidates = []string{call.Assign}
	}
	kept := slices.DeleteFunc(slices.Clone(candidates), func(name string) bool {
		return slices.Contains(words.ignored, name) || strings.HasSuffix(name, "Err")
	})
	// A (events, cancel) pair releases through its last value; the events channel is only read.
	return kept[max(len(kept)-1, 0):]
}

func enclosing(file *syntax.File, line int) (syntax.Function, bool) {
	for _, fn := range file.Functions {
		if span := fn.Span(); line >= span.Line && line <= span.EndLine {
			return fn, true
		}
	}
	return syntax.Function{}, false
}

func released(file *syntax.File, span syntax.Span, handles []string, words words) bool {
	within := func(line int) bool { return line >= span.Line && line <= span.EndLine }
	if slices.ContainsFunc(file.Escapes, func(escape syntax.Escape) bool {
		return within(escape.Line) && slices.Contains(handles, escape.Name)
	}) {
		return true
	}
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return within(call.Line) && touchesHandle(call, handles, words)
	})
}

func touchesHandle(call syntax.Call, handles []string, words words) bool {
	if call.Receiver == "" && slices.Contains(handles, call.Name) {
		return true
	}
	if slices.Contains(handles, call.Receiver) && slices.Contains(words.releases, call.Name) {
		return true
	}
	if slices.Contains(words.subscribes, call.Name) {
		return false
	}
	return slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
		return slices.Contains(handles, arg.Text) || isReleaseValue(arg.Text, handles, words)
	})
}

func isReleaseValue(text string, handles []string, words words) bool {
	for _, handle := range handles {
		for _, release := range words.releases {
			if text == handle+"."+release {
				return true
			}
		}
	}
	return false
}
