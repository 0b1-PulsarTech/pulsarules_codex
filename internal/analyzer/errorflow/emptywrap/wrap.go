package emptywrap

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func goLines(calls []syntax.Call) []int {
	var lines []int
	for _, call := range calls {
		if isEmptyErrorf(call) {
			lines = append(lines, call.Line)
		}
	}
	return lines
}

func isEmptyErrorf(call syntax.Call) bool {
	if call.Package != "fmt" || call.Name != "Errorf" || len(call.Args) != 2 {
		return false
	}
	format := call.Args[0]
	return format.HasStr && strings.TrimSpace(format.Str) == "%w"
}

func isBlankString(arg syntax.Arg) bool {
	return arg.HasStr && arg.Key == "" && strings.TrimSpace(arg.Str) == ""
}

func isConstructorName(call syntax.Call) bool {
	first, _ := utf8.DecodeRuneInString(call.Name)
	return call.Receiver == "" && unicode.IsUpper(first)
}

func isEmptyConstructor(call syntax.Call) bool {
	const causeKey = "cause"
	if !isConstructorName(call) || !slices.Equal(call.Keys, []string{causeKey}) {
		return false
	}
	// Dart records a named argument without its key, so the cause may be the one unlabelled value.
	causeSeen, others := false, 0
	for _, arg := range call.Args {
		switch {
		case arg.Key == causeKey || strings.HasPrefix(arg.Text, "{"):
			causeSeen = true
		case !isBlankString(arg):
			others++
		}
	}
	wantOthers := 1
	if causeSeen {
		wantOthers = 0
	}
	return others == wantOthers
}

func chainedRaiseLines(file *syntax.File, seen []int) []int {
	var lines []int
	for _, throw := range file.Throws {
		if throw.Kind != syntax.ThrowRaise || !throw.Chained || slices.Contains(seen, throw.Line) {
			continue
		}
		if raisesBlank(file.Calls, throw) {
			lines = append(lines, throw.Line)
		}
	}
	return lines
}

func raisesBlank(calls []syntax.Call, throw syntax.Throw) bool {
	for _, call := range calls {
		if call.Line == throw.Line && strings.HasSuffix(throw.Type, call.Name) {
			return !slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
				return !isBlankString(arg)
			})
		}
	}
	return true
}

func messageFor(lang language.ID) string {
	if lang == language.Go {
		return "fmt.Errorf with only the wrap verb adds no context; it only quiets wrapcheck"
	}
	return "an error built from its cause alone carries no message of its own"
}

func suggestionFor(lang language.ID) string {
	if lang == language.Go {
		return "add the domain error constructors (for example apperr.New*) to wrapcheck " +
			"ignore-sigs or ignore-package-globs, then return the constructor's error " +
			"directly; otherwise give the wrap a message that says what failed"
	}
	return "give the wrap a message that says what failed, or return the cause itself"
}
