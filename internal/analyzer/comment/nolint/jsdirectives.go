package nolint

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func jsSuppression(body string) (directive string, rules []string) {
	segment := strings.TrimSpace(body)
	for _, prefix := range []string{"biome-ignore-all", "biome-ignore-start", "biome-ignore"} {
		if rest, found := cutDirective(segment, prefix); found {
			return prefix, biomeCategories(rest)
		}
	}
	for _, prefix := range []string{
		"eslint-disable-next-line", "eslint-disable-line", "eslint-disable",
	} {
		if rest, found := cutDirective(segment, prefix); found {
			return prefix, eslintRules(rest)
		}
	}
	if rest, found := cutDirective(segment, "svelte-ignore"); found {
		return "svelte-ignore", svelteCodes(rest)
	}
	return "", nil
}

func svelteCodes(rest string) []string {
	words := strings.FieldsFunc(rest, func(char rune) bool {
		return char == ',' || unicode.IsSpace(char)
	})
	var codes []string
	for idx, word := range words {
		// Past the first word only a code-shaped one counts; the rest is prose.
		if strings.ContainsAny(word, "()") || (idx > 0 && !strings.ContainsAny(word, "_-")) {
			break
		}
		codes = appendNew(codes, word)
	}
	return codes
}

func eslintRules(rest string) []string {
	list, _, _ := strings.Cut(rest, " -- ")
	var rules []string
	for item := range strings.SplitSeq(list, ",") {
		rules = appendNew(rules, strings.TrimSpace(item))
	}
	return rules
}

func isSetInline(comments []syntax.Comment, spec lexer.CommentSyntax, rule string) bool {
	// An `eslint rule: level` comment configures its file over any config file.
	return slices.ContainsFunc(comments, func(comment syntax.Comment) bool {
		body := strings.TrimSpace(lexer.CommentBody(comment.Text, spec))
		rest, found := cutDirective(body, "eslint")
		return found && strings.Contains(rest, rule)
	})
}

func cutDirective(segment, prefix string) (rest string, found bool) {
	rest, found = strings.CutPrefix(segment, prefix)
	if !found || rest == "" || !unicode.IsSpace(rune(rest[0])) {
		return "", false
	}
	return rest, true
}

func biomeCategories(rest string) []string {
	list, _, _ := strings.Cut(rest, ":")
	var categories []string
	for word := range strings.FieldsSeq(list) {
		category, _, _ := strings.Cut(word, "(")
		categories = appendNew(categories, category)
	}
	return categories
}

func appendNew(rules []string, rule string) []string {
	if rule == "" || slices.Contains(rules, rule) {
		return rules
	}
	return append(rules, rule)
}
