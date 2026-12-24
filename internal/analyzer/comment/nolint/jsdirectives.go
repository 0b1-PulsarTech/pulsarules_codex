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
	return "", nil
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
