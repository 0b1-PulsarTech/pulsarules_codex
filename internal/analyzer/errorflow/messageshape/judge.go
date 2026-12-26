package messageshape

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func isConstructorName(call syntax.Call) bool {
	first, _ := utf8.DecodeRuneInString(call.Name)
	return call.Receiver == "" && unicode.IsUpper(first)
}

func messageArg(call syntax.Call, lang language.ID) (syntax.Arg, bool) {
	const messageKey = "message"
	if lang == language.Dart {
		if len(call.Args) == 0 || len(call.Keys) == len(call.Args) {
			return syntax.Arg{}, false
		}
		return call.Args[0], call.Args[0].IsText
	}
	for _, arg := range call.Args {
		if arg.Key == messageKey {
			return arg, arg.IsText
		}
	}
	for _, arg := range call.Args {
		if arg.Key == "" {
			return arg, arg.IsText
		}
	}
	return syntax.Arg{}, false
}

func judgeShape(lead, trail string, properNames []string) (string, bool) {
	const (
		messageCapital     = "error message starts with a capital"
		messagePunctuation = "error message ends with punctuation"
		messageBoth        = "error message starts with a capital and ends with punctuation"
	)
	capital := startsCapital(lead, properNames)
	punctuation := endsPunctuation(trail)
	switch {
	case capital && punctuation:
		return messageBoth, true
	case capital:
		return messageCapital, true
	case punctuation:
		return messagePunctuation, true
	default:
		return "", false
	}
}

func startsCapital(lead string, properNames []string) bool {
	text := strings.TrimLeftFunc(judgedText(lead), unicode.IsSpace)
	if text == "" || startsProperName(text, properNames) {
		return false
	}
	if end := strings.IndexFunc(text, unicode.IsSpace); end >= 0 {
		text = text[:end]
	}
	runes := []rune(text)
	if !unicode.IsUpper(runes[0]) {
		return false
	}
	if len(runes) == 1 {
		return true
	}
	lower := false
	for _, letter := range runes[1:] {
		if !unicode.IsLower(letter) {
			return false
		}
		lower = true
	}
	return lower
}

func judgedText(lead string) string {
	const separator = " | "
	if _, after, found := strings.CutLast(lead, separator); found {
		return after
	}
	return lead
}

func startsProperName(text string, properNames []string) bool {
	for _, name := range properNames {
		if name == "" || !strings.HasPrefix(text, name) {
			continue
		}
		rest := text[len(name):]
		if rest == "" {
			return true
		}
		next, _ := utf8.DecodeRuneInString(rest)
		if !unicode.IsLetter(next) {
			return true
		}
	}
	return false
}

func endsPunctuation(trail string) bool {
	trimmed := strings.TrimRightFunc(trail, unicode.IsSpace)
	if trimmed == "" {
		return false
	}
	switch trimmed[len(trimmed)-1] {
	case '.', '!', '?':
		return true
	default:
		return false
	}
}
