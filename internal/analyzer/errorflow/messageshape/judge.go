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

func judgeShape(lead, trail string) (string, bool) {
	const (
		messageCapital     = "error message starts with a capital"
		messagePunctuation = "error message ends with punctuation"
		messageBoth        = "error message starts with a capital and ends with punctuation"
	)
	capital := startsCapital(lead)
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

func startsCapital(lead string) bool {
	text := strings.TrimLeftFunc(lead, unicode.IsSpace)
	if text == "" {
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
