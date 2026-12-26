package errortypes

import (
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func IsConstructorName(call syntax.Call) bool {
	first, _ := utf8.DecodeRuneInString(call.Name)
	return call.Receiver == "" && unicode.IsUpper(first)
}
