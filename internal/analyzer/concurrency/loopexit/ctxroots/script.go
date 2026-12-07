package ctxroots

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Needs = syntax.CapCalls | syntax.CapFunctions | syntax.CapResults | syntax.CapComments

type signalOwner struct {
	span syntax.Span
	name string
}

func (checker Checker) Script(path string, file *syntax.File) []finding.Finding {
	return append(
		signalPositions(path, file, checker.position),
		freshSignals(path, file, checker.fresh)...,
	)
}

func signalPositions(path string, file *syntax.File, reporter finding.Reporter) []finding.Finding {
	var found []finding.Finding
	for _, fn := range file.Functions {
		if fn.Anonymous {
			continue
		}
		for index, param := range fn.ParamTypes {
			if index == 0 || param.Name == "_" || !isSignalType(param.Type) {
				continue
			}
			found = append(found, reporter.At(
				path, fn.Line,
				"AbortSignal is parameter "+strconv.Itoa(index+1)+" of "+fn.Name+", not the first",
				"make the AbortSignal the first parameter",
			))
			break
		}
	}
	return found
}

func isSignalType(text string) bool {
	return slices.ContainsFunc(strings.Split(text, "|"), func(part string) bool {
		return strings.TrimSpace(part) == "AbortSignal"
	})
}

func freshSignals(path string, file *syntax.File, reporter finding.Reporter) []finding.Finding {
	var found []finding.Finding
	report := func(call syntax.Call, chained func([]signalOwner, syntax.Call) bool) {
		owners := signalOwners(file, call.Line)
		if len(owners) == 0 || chained(owners, call) || isDetached(file, call.Line) {
			return
		}
		found = append(found, reporter.At(
			path,
			call.Line,
			"a fresh AbortController or timeout is created where an AbortSignal parameter is in scope",
			"chain it with AbortSignal.any([signal, ...]) or tag it with // detach: <why>",
		))
	}
	for _, made := range file.Constructions {
		if made.Name == "AbortController" && made.Receiver == "" {
			report(made, func(owners []signalOwner, _ syntax.Call) bool {
				return controllerChained(file, owners)
			})
		}
	}
	for _, call := range file.Calls {
		if call.Receiver == "AbortSignal" && call.Name == "timeout" {
			report(call, func(owners []signalOwner, timeout syntax.Call) bool {
				return insideAny(file, owners, timeout.Line)
			})
		}
	}
	return found
}

func signalOwners(file *syntax.File, line int) []signalOwner {
	var owners []signalOwner
	for _, fn := range file.Functions {
		span := fn.Span()
		if line < span.Line || line > span.EndLine {
			continue
		}
		for _, param := range fn.ParamTypes {
			if param.Name != "" && isSignalType(param.Type) {
				owners = append(owners, signalOwner{span: span, name: param.Name})
			}
		}
	}
	return owners
}

func controllerChained(file *syntax.File, owners []signalOwner) bool {
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		for _, owner := range owners {
			if call.Line < owner.span.Line || call.Line > owner.span.EndLine {
				continue
			}
			if mergesSignal(call, owner.name) || listensForAbort(call, owner.name) {
				return true
			}
		}
		return false
	})
}

func insideAny(file *syntax.File, owners []signalOwner, line int) bool {
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return line >= call.Line && line <= call.EndLine &&
			slices.ContainsFunc(owners, func(owner signalOwner) bool {
				return mergesSignal(call, owner.name)
			})
	})
}

func mergesSignal(call syntax.Call, name string) bool {
	return call.Receiver == "AbortSignal" && call.Name == "any" &&
		slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
			return slices.Contains(
				strings.FieldsFunc(arg.Text, func(char rune) bool {
					return char != '_' && char != '$' && !unicode.IsLetter(char) &&
						!unicode.IsDigit(char)
				}),
				name,
			)
		})
}

func listensForAbort(call syntax.Call, name string) bool {
	return call.Receiver == name && call.Name == "addEventListener" &&
		len(call.Args) > 0 && call.Args[0].Str == "abort"
}

func isDetached(file *syntax.File, line int) bool {
	return slices.ContainsFunc(file.Comments, func(comment syntax.Comment) bool {
		return (comment.Line == line || comment.Line == line-1) &&
			strings.HasPrefix(strings.TrimLeft(comment.Text, "/*# \t"), "detach:")
	})
}
