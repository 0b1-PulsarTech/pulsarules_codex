package nolint

import (
	"slices"
	"strings"
	"unicode"
)

func jsSuppression(body string) (directive string, rules []string) {
	segment := strings.TrimSpace(body)
	for _, prefix := range []string{"biome-ignore-all", "biome-ignore-start", "biome-ignore"} {
		if rest, found := cutDirective(segment, prefix); found {
			return prefix, biomeCategories(rest)
		}
	}
	return "", nil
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
