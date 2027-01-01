package mirror

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (pair side) choiceForm(lang language.ID) string {
	choice, ok := pair.choice(lang)
	if !ok {
		return ""
	}
	switch pair.role {
	case RoleValue, RoleArgument, RoleKey:
		if len(pair.changed()) != 1 {
			return ""
		}
		if pair.movesTest(lang) {
			return pair.firstForm(lang, choice)
		}
	}
	switch pair.role {
	case RoleValue:
		if pair.isBool() && pair.Then[0].Name == "=" {
			return pair.boolForm()
		}
		return "write the assignment once with " + choice
	case RoleArgument:
		return "write the call once with " + choice + " as the argument"
	case RoleKey:
		return "write the statement once with " + choice + " as the key"
	case RoleObject, RoleContainer:
		if !isPath(pair.then) || !isPath(pair.other) ||
			pair.isRebound() || pair.movesObject(lang) {
			return ""
		}
		name := pair.unused("target")
		return fmt.Sprintf(
			"name the object once under a name new to the function, %s = %s, and use %s",
			name,
			choice,
			name,
		)
	}
	return ""
}

func (pair side) firstForm(lang language.ID, choice string) string {
	if pair.then.Kind != syntax.PartLiteral || pair.other.Kind != syntax.PartLiteral {
		return ""
	}
	if pair.isBool() {
		choice = strings.TrimPrefix(strings.TrimPrefix(pair.boolForm(), "assign "), "itself, ")
		choice = strings.Replace(choice, " itself", "", 1)
	}
	lead := "name the value first"
	if lang == language.Dart && isNumber(pair.then) && isNumber(pair.other) {
		// An int literal becomes a double where one is expected, and an int variable does not.
		lead += ", with the type it is written to,"
	}
	return lead + " under a name new to the function, " + pair.unused("value") + " = " + choice +
		", and write the statements once"
}

func (pair side) unused(name string) string {
	parts := slices.Concat([]syntax.Part{pair.Condition}, pair.Then, pair.Else)
	if slices.ContainsFunc(parts, func(part syntax.Part) bool { return isNamed(part, name) }) {
		return "choice"
	}
	return name
}

func isNamed(part syntax.Part, name string) bool {
	if len(part.Parts) == 0 {
		return mentions(part.Text, name)
	}
	return slices.ContainsFunc(
		part.Parts,
		func(inner syntax.Part) bool { return isNamed(inner, name) },
	)
}

func isNumber(part syntax.Part) bool { return part.Text[0] >= '0' && part.Text[0] <= '9' }

func (pair side) choice(lang language.ID) (string, bool) {
	const maxLine = 80
	if !isInline(pair.then) || !isInline(pair.other) || !isTest(pair.Condition) ||
		lang == language.Python && isStaticTest(pair.Condition.Text) ||
		hasNarrowing(lang) && pair.hidesNarrowing(lang) {
		return "", false
	}
	text := fmt.Sprintf("%s ? %s : %s", pair.Condition.Text, pair.then.Text, pair.other.Text)
	if lang == language.Python {
		text = fmt.Sprintf("%s if %s else %s", pair.then.Text, pair.Condition.Text, pair.other.Text)
	}
	rest := 0
	for _, part := range pair.Else {
		rest = max(rest, len(part.Text)-len(pair.other.Text))
	}
	return text, rest+len(text) <= maxLine && !strings.Contains(text, "\n")
}

func isStaticTest(condition string) bool {
	// Python type checkers choose a side for these names only in an if statement.
	return slices.ContainsFunc(
		[]string{"TYPE_CHECKING", "sys.version_info", "sys.platform"},
		func(name string) bool { return mentions(condition, name) },
	)
}

func isInline(part syntax.Part) bool {
	switch part.Kind {
	case syntax.PartChoice, syntax.PartFixed, syntax.PartAssign:
		return false
	}
	if part.Name == "," {
		return false
	}
	for _, inner := range part.Parts {
		if !isInline(inner) {
			return false
		}
	}
	return true
}

func isTest(condition syntax.Part) bool {
	// A conditional, a yield and an assignment bind looser than the conditional they would go into.
	return isInline(syntax.Part{Kind: condition.Kind, Name: condition.Name})
}
