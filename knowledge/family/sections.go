package family

import "strings"

const levelConcept = 3

type sourceLine struct {
	text string
	line int
}

type section struct {
	level int
	title string
	line  int
	body  []sourceLine
}

type Source struct {
	Meta      []byte
	Body      string
	FirstLine int
}

func splitSections(body string, firstLine int) (preamble []sourceLine, sections []section) {
	if body == "" {
		return nil, nil
	}
	fence := ""
	for offset, text := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		current := sourceLine{text: text, line: firstLine + offset}
		fence = nextFence(fence, text)
		level, title := 0, ""
		if fence == "" && !isFenceLine(text) {
			level, title = heading(text)
		}
		switch {
		case level > 0:
			sections = append(sections, section{level: level, title: title, line: current.line})
		case len(sections) == 0:
			preamble = append(preamble, current)
		default:
			last := &sections[len(sections)-1]
			last.body = append(last.body, current)
		}
	}
	return preamble, sections
}

func isFenceLine(text string) bool { return fenceMarker(text) != "" }

func fenceMarker(text string) string {
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "```") {
		return "```"
	}
	if strings.HasPrefix(trimmed, "~~~") {
		return "~~~"
	}
	return ""
}

func nextFence(open, text string) string {
	marker := fenceMarker(text)
	if marker == "" {
		return open
	}
	if open == "" {
		return marker
	}
	if open == marker {
		return ""
	}
	return open
}

func heading(text string) (level int, title string) {
	hashes := len(text) - len(strings.TrimLeft(text, "#"))
	if hashes == 0 || hashes > levelConcept || len(text) == hashes || text[hashes] != ' ' {
		return 0, ""
	}
	return hashes, strings.TrimSpace(text[hashes:])
}
