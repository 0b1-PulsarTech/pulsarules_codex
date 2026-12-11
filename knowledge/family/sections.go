package family

import (
	"fmt"
	"slices"
	"strings"
)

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

type Verbatim struct {
	Name  string
	Lines []sourceLine
	Line  int
}

func verbatimName(title string) (string, bool) {
	switch title {
	case "Recipe", "Catalog", "Outputs", "Approved", "Rejected":
		return strings.ToLower(title), true
	}
	return "", false
}

func verbatimOf(blk block, name string) Verbatim {
	lines := slices.Clone(blk.head.body)
	for _, kid := range blk.kids {
		lines = append(lines, sourceLine{text: "### " + kid.title, line: kid.line})
		lines = append(lines, kid.body...)
	}
	return Verbatim{Name: name, Lines: trimBlank(lines), Line: blk.head.line}
}

func (base *Base) takeVerbatim(blk block, name string) error {
	if slices.ContainsFunc(base.Verbatim, func(have Verbatim) bool { return have.Name == name }) {
		return fmt.Errorf("%s:%d: duplicate section %q", base.Path, blk.head.line, blk.head.title)
	}
	item := verbatimOf(blk, name)
	if len(item.Lines) == 0 {
		return fmt.Errorf("%s:%d: section %q is empty", base.Path, blk.head.line, blk.head.title)
	}
	base.Verbatim = append(base.Verbatim, item)
	return nil
}

func targetRooted(target string) bool {
	return strings.HasSuffix(target, ".md") &&
		(strings.HasPrefix(target, "rules/") || strings.HasPrefix(target, "patterns/"))
}

func docLines(doc *Document) []sourceLine {
	texts := strings.Split(strings.TrimSuffix(doc.Text, "\n"), "\n")
	lines := make([]sourceLine, 0, len(texts))
	for pos, text := range texts {
		lines = append(lines, sourceLine{text: text, line: pos + 1})
	}
	return lines
}

func tableGap(body []sourceLine, pos int) bool {
	if pos == 0 || pos+1 >= len(body) {
		return false
	}
	before := strings.TrimSpace(body[pos-1].text)
	after := strings.TrimSpace(body[pos+1].text)
	return before != "" && !strings.HasPrefix(before, "|") && strings.HasPrefix(after, "|")
}
