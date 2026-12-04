package skillrank

import (
	"strings"
	"unicode"
)

const minStemLength = 3

type stemRule struct {
	suffix string
	repl   string
}

func tokenize(text string) []string {
	var tokens []string
	var word strings.Builder
	flush := func() {
		if word.Len() == 0 {
			return
		}
		if token := word.String(); !isStopword(token) {
			tokens = append(tokens, stem(token))
		}
		word.Reset()
	}
	for _, char := range text {
		folded := foldRune(unicode.ToLower(char))
		if folded < unicode.MaxASCII && (unicode.IsLetter(folded) || unicode.IsDigit(folded)) {
			word.WriteRune(folded)
			continue
		}
		flush()
	}
	flush()
	return tokens
}

func foldRune(char rune) rune {
	switch char {
	case 'à', 'á', 'â', 'ã', 'ä', 'å':
		return 'a'
	case 'ç':
		return 'c'
	case 'è', 'é', 'ê', 'ë':
		return 'e'
	case 'ì', 'í', 'î', 'ï':
		return 'i'
	case 'ñ':
		return 'n'
	case 'ò', 'ó', 'ô', 'õ', 'ö':
		return 'o'
	case 'ù', 'ú', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	}
	return char
}

func isStopword(word string) bool {
	switch word {
	case "a", "an", "the", "or", "and", "of", "to", "in", "on", "for", "with", "any", "is",
		"it", "be", "by", "at", "as", "that", "this", "from", "into", "my", "me", "we", "you",
		"i", "can", "do", "does", "should", "would", "how", "what", "please", "so", "if", "then":
		return true
	}
	return false
}

func stem(word string) string {
	for _, rule := range stemRules() {
		if len(word)-len(rule.suffix) < minStemLength || !strings.HasSuffix(word, rule.suffix) {
			continue
		}
		if rule.suffix == "s" && strings.HasSuffix(word, "ss") {
			continue
		}
		return finishStem(word[:len(word)-len(rule.suffix)] + rule.repl)
	}
	return finishStem(word)
}

func finishStem(word string) string {
	if len(word) > minStemLength && strings.HasSuffix(word, "e") {
		word = word[:len(word)-1]
	}
	last := len(word) - 1
	if last >= minStemLength && word[last] == word[last-1] &&
		!strings.ContainsRune("lsz", rune(word[last])) {
		return word[:last]
	}
	return word
}

func stemRules() []stemRule {
	return []stemRule{
		{"ies", "y"}, {"ings", ""}, {"ing", ""}, {"ed", ""}, {"es", ""}, {"s", ""}, {"ly", ""},
	}
}
