package identifier

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	acronyms []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			"acronyms", "acronyms a name spells in capitals",
			[]string{"ID", "HTTP", "URL", "JWT", "API", "RPC"},
			func(cfg *settings, value []string) { cfg.acronyms = value },
		),
	)
}

func (cfg settings) checkAcronym(file *syntax.File, bound syntax.Name) (violation, bool) {
	if bound.Dictated {
		return violation{}, false
	}
	// Python spells everything but a class in snake_case, where capitals carry no words.
	if file.Language == language.Python && bound.Kind != syntax.NameType {
		return violation{}, false
	}
	if bound.Kind == syntax.NameMethod && overrides(file, bound) {
		return violation{}, false
	}
	fixed := cfg.respell(bound.Name)
	if fixed == bound.Name {
		return violation{}, false
	}
	msg := fmt.Sprintf("name %q spells an acronym as a word, write %q", bound.Name, fixed)
	return violation{message: msg, remedy: "write the acronym in capitals"}, true
}

func overrides(file *syntax.File, bound syntax.Name) bool {
	for _, fn := range file.Functions {
		if fn.Name == bound.Name && fn.Line == bound.Line && fn.Override {
			return true
		}
	}
	return false
}

func (cfg settings) respell(name string) string {
	var fixed strings.Builder
	cursor := 0
	for _, word := range identwords.Split(name) {
		start := cursor + strings.Index(name[cursor:], word)
		fixed.WriteString(name[cursor:start])
		fixed.WriteString(cfg.spellWord(word))
		cursor = start + len(word)
	}
	fixed.WriteString(name[cursor:])
	return fixed.String()
}

func (cfg settings) spellWord(word string) string {
	first, _ := utf8.DecodeRuneInString(word)
	if !unicode.IsUpper(first) {
		return word
	}
	// "Https" is its own acronym, not the plural of HTTP.
	singular, isPlural := strings.CutSuffix(word, "s")
	isPlural = isPlural && !strings.EqualFold(word, "https")
	for _, acronym := range cfg.acronyms {
		switch {
		case strings.EqualFold(word, acronym):
			return strings.ToUpper(acronym)
		case isPlural && strings.EqualFold(singular, acronym):
			return strings.ToUpper(acronym) + "s"
		}
	}
	return word
}
