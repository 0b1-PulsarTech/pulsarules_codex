package correction

import (
	"slices"
	"strings"
	"unicode"
)

func foldAccents() *strings.Replacer {
	return strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
		"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c",
	)
}

func Normalize(text string) string {
	lowered := foldAccents().Replace(strings.ToLower(text))
	kept := make([]string, 0)
	for field := range strings.FieldsSeq(stripCode(lowered)) {
		if !isPathOrURL(field) {
			kept = append(kept, field)
		}
	}
	return strings.Join(kept, " ")
}

func stripCode(text string) string {
	return removeSpans(removeSpans(text, "```"), "`")
}

func removeSpans(text, fence string) string {
	var out strings.Builder
	for index, part := range strings.Split(text, fence) {
		if index%2 == 0 {
			out.WriteString(part)
			out.WriteByte(' ')
		}
	}
	return out.String()
}

func isPathOrURL(field string) bool {
	return strings.ContainsRune(field, '/') || strings.HasPrefix(field, "~") ||
		strings.Contains(field, "://")
}

func words(clean string) []string {
	return strings.FieldsFunc(clean, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '\'' && char != '-' &&
			char != '_'
	})
}

func stem(word string) string {
	for _, suffix := range []string{"ing", "ed", "es", "s"} {
		if len(word) > len(suffix)+2 && strings.HasSuffix(word, suffix) {
			return strings.TrimSuffix(word, suffix)
		}
	}
	return word
}

func contentWords(text string, skip map[string]struct{}) []string {
	const minLength = 3
	var found []string
	for _, word := range words(Normalize(text)) {
		word = strings.Trim(word, "'-_")
		if _, isStop := skip[word]; !isStop && len(word) >= minLength {
			found = append(found, stem(word))
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func stopwords() map[string]struct{} {
	list := strings.Fields(`the and for that this with you your are was not but have has had can
		will would should could from into onto over than then them they their there here what when
		which while about just only also very more some any all out too its it's i'm don't dont
		never stop wrong please again nao nunca pare errado errada novo falei disse para com uma
		que por mais como isso esse essa dos das nos nas seu sua ainda faca fazer uns`)
	skip := make(map[string]struct{}, len(list))
	for _, word := range list {
		skip[word] = struct{}{}
	}
	return skip
}
