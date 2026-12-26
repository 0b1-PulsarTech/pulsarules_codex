package rawelement

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type shape struct {
	entry    banlist.Entry
	selector selector
}

type selector struct {
	tag      string
	classes  []string
	attrs    []syntax.MarkupAttr
	property string
	value    string
}

func parseSelector(text string) (selector, bool) {
	if text == "" {
		return selector{}, false
	}
	if text[0] == '{' {
		return parseStyleSelector(text)
	}
	if strings.ContainsAny(text, " \t\r\n") {
		return selector{}, false
	}
	return parseElementSelector(text)
}

func parseStyleSelector(text string) (selector, bool) {
	const minStyleSelector = 3
	if len(text) < minStyleSelector || text[len(text)-1] != '}' {
		return selector{}, false
	}
	inner := text[1 : len(text)-1]
	colon := strings.IndexByte(inner, ':')
	if colon <= 0 {
		return selector{}, false
	}
	property := strings.TrimSpace(inner[:colon])
	value := strings.TrimSpace(inner[colon+1:])
	if property == "" || value == "" || strings.ContainsAny(property, " \t\r\n") {
		return selector{}, false
	}
	return selector{property: property, value: value}, true
}

func parseElementSelector(text string) (selector, bool) {
	sel := selector{}
	pos := 0
	if text[0] != '.' && text[0] != '[' {
		tag, next, ok := readTag(text)
		if !ok {
			return selector{}, false
		}
		sel.tag = tag
		pos = next
	}
	for pos < len(text) {
		switch text[pos] {
		case '.':
			name, next, ok := readClass(text, pos+1)
			if !ok {
				return selector{}, false
			}
			sel.classes = append(sel.classes, name)
			pos = next
		case '[':
			attr, next, ok := readAttr(text, pos)
			if !ok {
				return selector{}, false
			}
			sel.attrs = append(sel.attrs, attr)
			pos = next
		default:
			return selector{}, false
		}
	}
	if sel.tag == "" && len(sel.classes) == 0 && len(sel.attrs) == 0 {
		return selector{}, false
	}
	return sel, true
}

func readTag(text string) (string, int, bool) {
	pos := 0
	for pos < len(text) && isTagChar(text[pos]) {
		pos++
	}
	if pos == 0 {
		return "", pos, false
	}
	return text[:pos], pos, true
}

func readClass(text string, start int) (string, int, bool) {
	pos := start
	for pos < len(text) && text[pos] != '.' && text[pos] != '[' {
		if !isNameChar(text[pos]) {
			return "", pos, false
		}
		pos++
	}
	if pos == start {
		return "", pos, false
	}
	return text[start:pos], pos, true
}

func readAttr(text string, pos int) (syntax.MarkupAttr, int, bool) {
	end := strings.IndexByte(text[pos+1:], ']')
	if end < 0 {
		return syntax.MarkupAttr{}, pos, false
	}
	inner := text[pos+1 : pos+1+end]
	name, value, hasValue := strings.Cut(inner, "=")
	if name == "" || (hasValue && value == "") {
		return syntax.MarkupAttr{}, pos, false
	}
	for idx := 0; idx < len(name); idx++ {
		if !isNameChar(name[idx]) {
			return syntax.MarkupAttr{}, pos, false
		}
	}
	return syntax.MarkupAttr{Name: name, Value: value}, pos + 1 + end + 1, true
}

func isTagChar(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9') || char == '-' || char == '_' || char == ':'
}

func isNameChar(char byte) bool {
	return isTagChar(char) || char == '@' || char == '?'
}

func (sel selector) matches(node syntax.MarkupNode) bool {
	if sel.property != "" {
		return sel.matchesStyle(node)
	}
	return sel.matchesElement(node)
}

func (sel selector) matchesStyle(node syntax.MarkupNode) bool {
	return node.Kind == syntax.MarkupStyle &&
		strings.EqualFold(sel.property, node.Name) &&
		normalizeValue(sel.value) == normalizeValue(node.Value)
}

func (sel selector) matchesElement(node syntax.MarkupNode) bool {
	if node.Kind != syntax.MarkupElement {
		return false
	}
	if sel.tag != "" && node.Name != sel.tag {
		return false
	}
	classes := classWords(node.Attrs)
	for _, wanted := range sel.classes {
		if !slices.Contains(classes, wanted) {
			return false
		}
	}
	for _, wanted := range sel.attrs {
		if !hasAttr(node.Attrs, wanted) {
			return false
		}
	}
	return true
}
