package knowledge

import (
	"errors"
	"strings"
	"unicode"
)

func FirstSentence(text string) string {
	dot := -1
	for offset, char := range text {
		// A dot is one byte, so the next rune visited is the one right after it.
		if dot >= 0 {
			if unicode.IsSpace(char) {
				return text[:dot+1]
			}
			dot = -1
		}
		if char == '.' {
			dot = offset
		}
	}
	if dot >= 0 {
		return text[:dot+1]
	}
	return text
}

func firstBlockquote(body string) string {
	var quote []string
	for line := range strings.SplitSeq(body, "\n") {
		trimmed := strings.TrimSpace(line)
		// The summary is the blockquote before any define; one inside a section is content.
		if strings.HasPrefix(trimmed, "{{define") {
			break
		}
		rest, ok := strings.CutPrefix(trimmed, ">")
		if !ok {
			if quote == nil {
				continue
			}
			break
		}
		quote = append(quote, strings.TrimSpace(rest))
	}
	return strings.Join(quote, " ")
}

func splitFrontmatter(raw []byte) (meta []byte, body string, err error) {
	const fence = "---"

	content := string(raw)
	if !strings.HasPrefix(content, fence+"\n") {
		return nil, "", errors.New("missing opening frontmatter fence")
	}
	rest := content[len(fence)+1:]

	// The common case: a closing fence on its own line, with a body after it.
	closeIdx := strings.Index(rest, "\n"+fence+"\n")
	if closeIdx >= 0 {
		return []byte(rest[:closeIdx]), rest[closeIdx+len("\n"+fence)+1:], nil
	}
	// No body: the rest ends with a closing fence.
	header, ok := strings.CutSuffix(rest, "\n"+fence)
	if !ok {
		return nil, "", errors.New("missing closing frontmatter fence")
	}
	return []byte(header), "", nil
}
