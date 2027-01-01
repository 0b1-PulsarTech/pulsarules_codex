package mirror

import (
	"strings"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "mirrored-if"

type Advice struct{ Message, Suggestion string }

type side struct {
	syntax.Twin
	point
}

func Advise(lang language.ID, twin syntax.Twin) (Advice, bool) {
	spot, ok := pointOf(twin.Then, twin.Else)
	if !ok {
		return Advice{}, false
	}
	pair := side{Twin: twin, point: spot}
	suggestion := ""
	if lang == language.Go {
		suggestion = pair.goForm()
	} else {
		suggestion = pair.choiceForm(lang)
	}
	if suggestion == "" {
		return Advice{}, false
	}
	return Advice{
		Message: "both sides of this if are the same statement and differ only in " +
			quote(spot.then, "if") + " and " + quote(spot.other, "else"),
		Suggestion: suggestion,
	}, true
}

func (pair side) isBool() bool {
	then, other := strings.ToLower(pair.then.Text), strings.ToLower(pair.other.Text)
	return pair.role == RoleValue &&
		(then == "true" && other == "false" || then == "false" && other == "true")
}

func (pair side) boolForm() string {
	if strings.EqualFold(pair.then.Text, "true") {
		return "assign the condition itself, as a boolean"
	}
	return "assign the negated condition, as a boolean"
}

func (pair side) goBool(target syntax.Part) string {
	if mentions(pair.Condition.Text, target.Text) {
		return ""
	}
	form := pair.boolForm()
	switch pair.Condition.Name {
	case "==", "!=", "<", "<=", ">", ">=":
		return form
	}
	if pair.Types[target.Text] == "bool" {
		return form
	}
	return strings.TrimSuffix(form, "as a boolean") + "converted to the type of " + target.Text +
		" when it is not bool"
}

func quote(part syntax.Part, side string) string {
	// A cut literal leaves its quote open, so a long one is named and not shown.
	const limit = 40
	if utf8.RuneCountInString(part.Text) <= limit && !strings.Contains(part.Text, "\n") {
		return part.Text
	}
	kind := "expression"
	if part.Kind == syntax.PartLiteral {
		kind = "literal"
	}
	return "the long " + kind + " of the " + side + " side"
}

func isWordByte(char byte) bool {
	return char == '_' || char == '$' || char >= '0' && char <= '9' ||
		char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= utf8.RuneSelf
}

func mentions(text, name string) bool {
	for offset := 0; name != ""; {
		idx := strings.Index(text[offset:], name)
		if idx < 0 {
			return false
		}
		start, end := offset+idx, offset+idx+len(name)
		if (start == 0 || !isWordByte(text[start-1])) &&
			(end == len(text) || !isWordByte(text[end])) {
			return true
		}
		offset = end
	}
	return false
}

func rootOf(part syntax.Part) syntax.Part {
	for part.Kind == syntax.PartMember || part.Kind == syntax.PartIndex {
		part = part.Parts[0]
	}
	return part
}
