package markdownlink

import (
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

func anchorsIn(src string) map[string]bool {
	src = withoutComments(src)
	code := markdown.CodeIn(".md", src)
	anchors := map[string]bool{}
	repeats := map[string]int{}
	offset, previous := 0, ""
	for text := range strings.SplitAfterSeq(src, "\n") {
		line := unquoted(text)
		start := offset
		offset += len(text)
		// A line only some reading takes for code still counts, so no real heading is missed.
		if code.Certain(start) {
			previous = ""
			continue
		}
		for _, name := range explicitAnchors(line) {
			anchors[strings.ToLower(name)] = true
		}
		title, isHeading := heading(line, previous)
		previous = line
		if !isHeading {
			continue
		}
		if _, identifier, hasID := cutID(title); hasID {
			anchors[strings.ToLower(identifier)] = true
		}
		for _, slug := range slugsOf(title) {
			if count := repeats[slug]; count > 0 {
				anchors[slug+"-"+strconv.Itoa(count)] = true
			}
			repeats[slug]++
			anchors[slug] = true
		}
	}
	return anchors
}

func unquoted(text string) string {
	line := strings.TrimSpace(text)
	for strings.HasPrefix(line, ">") {
		line = strings.TrimSpace(line[1:])
	}
	return line
}

func heading(line, previous string) (string, bool) {
	const maxLevel = 6
	body := strings.TrimLeft(line, "#")
	level := len(line) - len(body)
	if level > 0 && level <= maxLevel && (body == "" || body[0] == ' ' || body[0] == '\t') {
		return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(body), "#")), true
	}
	isUnderline := line != "" && (strings.Trim(line, "=") == "" || strings.Trim(line, "-") == "")
	return previous, isUnderline && previous != ""
}

func explicitAnchors(line string) []string {
	var names []string
	for _, key := range []string{" id=", " name="} {
		// The attribute may open the line, when its tag began on the one before.
		for rest := " " + line; ; {
			_, after, found := strings.Cut(rest, key)
			if !found {
				break
			}
			rest = after
			if name := attributeValue(after); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

func attributeValue(text string) string {
	for _, quote := range []string{`"`, "'"} {
		if quoted, isQuoted := strings.CutPrefix(text, quote); isQuoted {
			value, _, _ := strings.Cut(quoted, quote)
			return value
		}
	}
	if end := strings.IndexAny(text, " \t>"); end >= 0 {
		return text[:end]
	}
	return text
}
