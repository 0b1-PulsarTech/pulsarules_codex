package markdownlink

import (
	"slices"
	"strings"
	"unicode"
)

func slugsOf(title string) []string {
	// Hosts differ on the markup a title carries, so each reading of it counts.
	readings := []string{title, plainText(title)}
	slugs := make([]string, 0, 2*len(readings))
	for _, reading := range readings {
		// Brackets in a row are a reference link or an index such as grid[0][1].
		slugs = append(slugs, slugOf(reading), slugOf(withoutTargets(reading, "][", "]")))
	}
	slices.Sort(slugs)
	return slices.Compact(slugs)
}

func plainText(title string) string {
	body, _, _ := cutID(title)
	parts := strings.Split(body, "`")
	for idx := range parts {
		// The odd parts sit between backticks, where markup is text.
		if idx%2 == 0 {
			parts[idx] = withoutEmphasis(withoutTags(parts[idx]))
		}
	}
	return strings.TrimSpace(strings.Join(parts, "`"))
}

func cutID(title string) (body, identifier string, hasID bool) {
	at := strings.LastIndex(title, "{#")
	if at < 0 || !strings.HasSuffix(title, "}") {
		return title, "", false
	}
	return strings.TrimSpace(title[:at]), title[at+len("{#") : len(title)-1], true
}

func withoutTags(text string) string {
	var kept strings.Builder
	for {
		before, rest, found := strings.Cut(text, "<")
		tag, after, isClosed := strings.Cut(rest, ">")
		if !found || !isClosed {
			kept.WriteString(text)
			return kept.String()
		}
		kept.WriteString(before)
		// An address between angle brackets is shown, not a tag.
		if strings.Contains(tag, "://") {
			kept.WriteString(tag)
		}
		text = after
	}
}

func withoutEmphasis(text string) string {
	words := strings.FieldsFunc(text, func(char rune) bool {
		return char != '_' && !unicode.IsLetter(char) && !unicode.IsDigit(char)
	})
	for _, word := range words {
		text = strings.Replace(text, word, strings.Trim(word, "_"), 1)
	}
	return text
}

func slugOf(title string) string {
	var slug strings.Builder
	for _, char := range strings.ToLower(withoutTargets(title, "](", ")")) {
		switch {
		case char == ' ':
			slug.WriteByte('-')
		case char == '-', char == '_', unicode.IsLetter(char), unicode.IsDigit(char),
			unicode.IsMark(char):
			slug.WriteRune(char)
		}
	}
	return slug.String()
}

func withoutTargets(title, opening, closing string) string {
	for {
		before, rest, found := strings.Cut(title, opening)
		if !found {
			return title
		}
		_, after, isClosed := strings.Cut(rest, closing)
		if !isClosed {
			return title
		}
		title = before + after
	}
}
