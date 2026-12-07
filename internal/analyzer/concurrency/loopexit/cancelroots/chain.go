package cancelroots

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func abortChained(file *syntax.File, owners []owner, site rootSite) bool {
	if site.constructed {
		return controllerChained(file, owners)
	}
	return insideAny(file, owners, site.call.Line)
}

func tokenChained(_ *syntax.File, owners []owner, site rootSite) bool {
	return slices.ContainsFunc(site.call.Args, func(arg syntax.Arg) bool {
		return slices.ContainsFunc(owners, func(held owner) bool {
			return arg.Ident == held.name || slices.Contains(arg.Idents, held.name)
		})
	})
}

func controllerChained(file *syntax.File, owners []owner) bool {
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		for _, held := range owners {
			if call.Line < held.span.Line || call.Line > held.span.EndLine {
				continue
			}
			if mergesSignal(call, held.name) || listensForAbort(call, held.name) {
				return true
			}
		}
		return false
	})
}

func insideAny(file *syntax.File, owners []owner, line int) bool {
	return slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
		return line >= call.Line && line <= call.EndLine &&
			slices.ContainsFunc(owners, func(held owner) bool {
				return mergesSignal(call, held.name)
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
