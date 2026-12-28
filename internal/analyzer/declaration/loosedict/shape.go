package loosedict

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type shape struct {
	heads      []string
	untyped    []string
	open, end  rune
	looseBare  bool
	looseTexts []string
	// anyKey is Go only: the other languages already accept every key.
	anyKey bool
}

func shapeOf(lang language.ID) shape {
	switch lang {
	case language.Go:
		return shape{looseTexts: []string{"map[string]any", "map[string]interface{}"}}
	case language.Python:
		return shape{
			heads:   []string{"dict", "Dict", "Mapping", "MutableMapping"},
			untyped: []string{"Any", "typing.Any", "object"},
			open:    '[', end: ']', looseBare: true,
		}
	case language.Dart:
		return shape{
			heads:   []string{"Map"},
			untyped: []string{"dynamic", "Object", "Object?"},
			open:    '<', end: '>', looseBare: true,
		}
	}
	return shape{
		heads:   []string{"Record", "Map", "ReadonlyMap"},
		untyped: []string{"any", "unknown"},
		open:    '<', end: '>',
		looseTexts: []string{"]:any", "]:unknown"},
	}
}

func (shape shape) firstLoose(fn syntax.Function) string {
	texts := make([]string, 0, len(fn.ParamTypes)+len(fn.Results)+1)
	for _, param := range fn.ParamTypes {
		texts = append(texts, param.Type)
	}
	for _, result := range fn.Results {
		texts = append(texts, result.Type)
	}
	texts = append(texts, fn.Returns)
	return shape.firstLooseText(texts)
}

func (shape shape) isLoose(text string) bool {
	text = strings.Join(strings.Fields(strings.Trim(text, `"'`)), "")
	if slices.ContainsFunc(shape.looseTexts, func(loose string) bool {
		_, tail, isFound := strings.Cut(text, loose)
		return isFound && (tail == "" || !isWordRune(rune(tail[0])))
	}) {
		return true
	}
	for start, char := range text {
		if !isWordRune(char) || start > 0 && isWordRune(rune(text[start-1])) {
			continue
		}
		word := leadingWord(text[start:])
		if slices.Contains(shape.heads, word) && shape.isLooseArgs(text[start+len(word):]) {
			return true
		}
	}
	return false
}

func (shape shape) isLooseArgs(tail string) bool {
	if !strings.HasPrefix(tail, string(shape.open)) {
		return shape.looseBare
	}
	depth, last := 0, 1
	for idx, char := range tail {
		switch char {
		case '[', '<', '{', '(':
			depth++
		case ',':
			if depth == 1 {
				last = idx + 1
			}
		case ']', '>', '}', ')':
			depth--
		}
		if depth == 0 {
			return char == shape.end && slices.Contains(shape.untyped, tail[last:idx])
		}
	}
	return false
}

func leadingWord(text string) string {
	size := strings.IndexFunc(text, func(char rune) bool { return !isWordRune(char) })
	if size < 0 {
		return text
	}
	return text[:size]
}

func isWordRune(char rune) bool {
	return char == '_' || char == '$' || unicode.IsLetter(char) || unicode.IsDigit(char)
}
