package numbers

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func InExpression(body string, firstLine int) []syntax.Number {
	code := expressionOf(body)
	if strings.TrimSpace(code) == "" {
		return nil
	}
	wrapped := "(" + code + "\n)"
	return find(tsparse.Parse(wrapped, core.ScriptKindTS), wrapped, firstLine, 1)
}

func expressionOf(body string) string {
	trimmed := strings.TrimLeft(body, " \t\r\n")
	lead := len(body) - len(trimmed)
	switch {
	case strings.HasPrefix(trimmed, "..."):
		return blankHead(body, lead+len("..."))
	case trimmed == "" || !strings.ContainsRune("#:@/", rune(trimmed[0])):
		return body
	}
	word := trimmed[1:]
	end := strings.IndexAny(word, " \t\r\n")
	if end < 0 {
		end = len(word)
	}
	keyword := word[:end]
	headEnd := lead + 1 + end
	bindingOnly := []string{"snippet", "then", "catch"}
	exprHeads := []string{"if", "key", "html", "render", "debug", "const", "each", "await", "else"}
	switch {
	case trimmed[0] == '/', slices.Contains(bindingOnly, keyword):
		return blankHead(body, len(body))
	case !slices.Contains(exprHeads, keyword):
		return body
	}
	return afterKeyword(body, headEnd, keyword)
}

func afterKeyword(body string, headEnd int, keyword string) string {
	rest := body[headEnd:]
	if keyword == "else" {
		if after, found := strings.CutPrefix(strings.TrimLeft(rest, " \t\r\n"), "if"); found {
			return blankHead(body, len(body)-len(after))
		}
		return blankHead(body, len(body))
	}
	if keyword == "each" {
		return blankHead(body[:headEnd]+cutAt(rest, " as "), headEnd)
	}
	if keyword == "await" {
		return blankHead(body[:headEnd]+cutAt(rest, " then "), headEnd)
	}
	return blankHead(body, headEnd)
}

func cutAt(rest, separator string) string {
	depth := 0
	for idx := range len(rest) {
		switch rest[idx] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
		if depth == 0 && strings.HasPrefix(rest[idx:], separator) {
			return rest[:idx] + blankHead(rest[idx:], len(rest)-idx)
		}
	}
	return rest
}

func blankHead(body string, width int) string {
	buf := []byte(body)
	for idx := range min(width, len(buf)) {
		if buf[idx] != '\n' {
			buf[idx] = ' '
		}
	}
	return string(buf)
}
