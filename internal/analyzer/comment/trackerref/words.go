package trackerref

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type word struct {
	text       string
	endsClause bool
}

func wordsOf(text string) []word {
	var words []word
	for field := range strings.FieldsSeq(lexer.WithoutCodeSpans(text)) {
		words = append(words, split(field)...)
	}
	if len(words) > 0 {
		words[len(words)-1].endsClause = true
	}
	return words
}

func split(field string) []word {
	const closers = ".!,;:?)]}>\"'*"
	if strings.Contains(field, "://") {
		start := strings.LastIndexAny(field[:strings.Index(field, "://")], "([<{\"'") + 1
		return []word{{text: strings.TrimRight(field[start:], closers), endsClause: true}}
	}
	// A [[rule]] link is followed by a clause number, not by an issue number.
	if strings.HasPrefix(field, "[[") {
		return []word{{text: "clause"}}
	}
	parts := strings.FieldsFunc(field, func(char rune) bool {
		return strings.ContainsRune("()[]{}<>,;:\"'?*", char)
	})
	words := make([]word, 0, len(parts))
	for idx, part := range parts {
		trimmed := strings.TrimRight(part, closers)
		endsClause := idx < len(parts)-1 || strings.ContainsRune(closers, rune(field[len(field)-1]))
		words = append(words, word{text: trimmed, endsClause: endsClause})
	}
	return words
}
