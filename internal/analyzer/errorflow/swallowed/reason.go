package swallowed

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isExplained(swallow syntax.Swallow, file *syntax.File) bool {
	isCallback := swallow.Line == swallow.EndLine &&
		slices.ContainsFunc(file.Calls, func(call syntax.Call) bool {
			return call.Line == swallow.Line && isRejection(call)
		})
	return slices.ContainsFunc(file.Comments, func(comment syntax.Comment) bool {
		isInside := swallow.Line <= comment.Line && comment.Line <= swallow.EndLine
		// A formatter leaves no room for a comment in a one-line callback.
		isAbove := isCallback && comment.Own && comment.EndLine == swallow.Line-1
		return (isInside || isAbove) && isReason(withoutDirectives(comment.Text))
	})
}

func isRejection(call syntax.Call) bool {
	// Via holds the method of a call made on the result of another call.
	method := cmp.Or(call.Name, call.Via[strings.LastIndex(call.Via, ".")+1:])
	return method == "catch" || method == "catchError"
}

func withoutDirectives(text string) string {
	directives := []string{
		"noqa",
		"pragma:",
		"pragma no ",
		"type: ignore",
		"type:ignore",
		"nosec",
		"nosemgrep",
		"pylint:",
		"pyright:",
		"mypy:",
		"ruff:",
		"eslint-",
		"@ts-",
		"istanbul ignore",
		"c8 ignore",
		"v8 ignore",
	}
	var kept []string
	for part := range strings.SplitSeq(strings.ReplaceAll(text, "//", "#"), "#") {
		body := withoutLintIDs(strings.TrimLeft(part, "/* \t"))
		if slices.ContainsFunc(directives, func(prefix string) bool {
			return strings.HasPrefix(body, prefix)
		}) {
			_, reason, _ := strings.Cut(strings.ReplaceAll(body, " -- ", " - "), " - ")
			body = reason
		}
		kept = append(kept, body)
	}
	return strings.Join(kept, " ")
}

func withoutLintIDs(body string) string {
	for _, prefix := range []string{"ignore:", "ignore_for_file:"} {
		if rest, isIgnore := strings.CutPrefix(body, prefix); isIgnore {
			// A Dart lint id is snake_case, and prose after the same word is a reason.
			words := slices.DeleteFunc(strings.Fields(rest), func(word string) bool {
				return strings.Contains(word, "_")
			})
			return strings.Join(words, " ")
		}
	}
	return body
}

func isReason(text string) bool {
	const minWords = 2
	words := strings.FieldsFunc(strings.ToLower(text), func(char rune) bool {
		return !unicode.IsLetter(char) && char != '\''
	})
	if len(words) < minWords || isPending(words[0]) {
		return false
	}
	return slices.ContainsFunc(words, func(word string) bool { return !isFiller(word) })
}

func isPending(word string) bool {
	return word == "todo" || word == "fixme" || word == "xxx" || word == "hack"
}

func isFiller(word string) bool {
	const (
		glue = " a an all and any are be do does here in is it just no not now of on " +
			"the these this to we "
		silence = "catch caught continue drop empty error errors exception exceptions " +
			"failure failures handle handled ignore ignored ignores ignoring intentional " +
			"intentionally noop nop nothing op pass silence silent silently skip swallow swallowed "
	)
	return strings.Contains(glue+silence, " "+word+" ")
}
