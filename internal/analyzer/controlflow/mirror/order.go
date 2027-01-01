package mirror

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (pair side) changed() []int {
	var changed []int
	for idx := range pair.Then {
		if pair.Then[idx].Text != pair.Else[idx].Text {
			changed = append(changed, idx)
		}
	}
	return changed
}

func (pair side) isRebound() bool {
	// Whatever runs between two uses may replace a member, and a call or a setter even a plain name.
	return pair.changed()[len(pair.changed())-1] > 0 || pair.isRepeated()
}

func (pair side) isRepeated() bool {
	return slices.ContainsFunc(pair.changed(), func(idx int) bool {
		return pair.uses(pair.Then[idx], pair.Else[idx]) > 1
	})
}

func (pair side) uses(then, other syntax.Part) int {
	if then.Text == pair.then.Text && other.Text == pair.other.Text {
		return 1
	}
	count := 0
	for idx := range min(len(then.Parts), len(other.Parts)) {
		count += pair.uses(then.Parts[idx], other.Parts[idx])
	}
	return count
}

func (pair side) movesObject(lang language.ID) bool {
	at := pair.changed()[0]
	return slices.ContainsFunc(pair.before(pair.Then[at], pair.Else[at], lang), mayRun)
}

func (pair side) movesTest(lang language.ID) bool {
	// A conditional inside the statement runs the condition after whatever the statement runs first.
	stmt := pair.Then[pair.changed()[0]]
	if pair.changed()[0] > 0 || pair.isRepeated() || pair.movesObject(lang) ||
		pair.isOperand(stmt) {
		return true
	}
	if isInert(pair.Condition) {
		return false
	}
	// A condition that runs code may replace a name or a method the statement has already read.
	isWhole := stmt.Kind == syntax.PartAssign && stmt.Parts[1].Text == pair.then.Text &&
		stmt.Parts[0].Text == pair.Else[0].Parts[0].Text
	return !isWhole || slices.ContainsFunc(pair.before(stmt, pair.Else[0], lang), isRebindable)
}

func isInert(test syntax.Part) bool {
	switch test.Name {
	case "!", "not":
		return test.Kind == syntax.PartWrap && isInert(test.Parts[0])
	case "==", "!=":
		// Comparing with null calls no operator that a program can write.
		isNull := func(operand syntax.Part) bool { return operand.Text == "null" }
		return slices.ContainsFunc(test.Parts, isNull) && allPlain(test.Parts)
	case "is", "is not", "===", "!==":
		return test.Kind == syntax.PartWrap && allPlain(test.Parts)
	}
	return test.Kind == syntax.PartLiteral || test.Kind == syntax.PartName
}

func allPlain(operands []syntax.Part) bool {
	return !slices.ContainsFunc(operands, func(operand syntax.Part) bool {
		if operand.Kind == syntax.PartWrap && operand.Name == "typeof" {
			operand = operand.Parts[0]
		}
		return operand.Kind != syntax.PartName && operand.Kind != syntax.PartLiteral
	})
}

func (pair side) isOperand(part syntax.Part) bool {
	// A conditional written beside an operator takes the operator into its condition or its last side.
	isLabel := len(part.Parts) == 1 && strings.TrimRight(part.Name, ":=") != part.Name
	return slices.ContainsFunc(part.Parts, func(inner syntax.Part) bool {
		return part.Kind == syntax.PartWrap && !isLabel && inner.Text == pair.then.Text ||
			pair.isOperand(inner)
	})
}

func isRebindable(part syntax.Part) bool {
	return part.Kind != syntax.PartLiteral && part.Text != "this"
}

func mayRun(part syntax.Part) bool {
	// A member or an index may be a getter.
	return hasEffect(part) || isStored(part) || isOperated(part) || isOpaque(part)
}

func isOpaque(part syntax.Part) bool {
	// A list, a template or a tag is kept as text, so a getter or an await inside it is not seen.
	switch part.Kind {
	case syntax.PartOther, syntax.PartFixed, syntax.PartChoice:
		text := part.Text
		if digits := strings.TrimPrefix(text, "-"); digits != "" && digits[0] <= '9' {
			text = digits
		}
		return slices.ContainsFunc([]byte(text), func(char byte) bool {
			return char == '$' || !isWordByte(char)
		})
	}
	return slices.ContainsFunc(part.Parts, isOpaque)
}

func isOperated(part syntax.Part) bool {
	// An operator may be overloaded. A named argument wraps one part only.
	isOperator := part.Kind == syntax.PartWrap &&
		(len(part.Parts) == 2 || slices.Contains([]string{"-", "+", "~", "not"}, part.Name))
	return isOperator && slices.ContainsFunc(part.Parts, isRebindable) ||
		slices.ContainsFunc(part.Parts, isOperated)
}

func (pair side) before(then, other syntax.Part, lang language.ID) []syntax.Part {
	var before []syntax.Part
	target := 0
	parts, others := slices.Clone(then.Parts), slices.Clone(other.Parts)
	if lang == language.Python && then.Kind == syntax.PartAssign && then.Name == "=" {
		slices.Reverse(parts)
		slices.Reverse(others)
		target = 1
	}
	for idx, part := range parts {
		if part.Text != others[idx].Text {
			if part.Text == pair.then.Text {
				return before
			}
			return append(before, pair.before(part, others[idx], lang)...)
		}
		isTarget := then.Kind == syntax.PartAssign && then.Name == "=" && idx == target
		isCallee := then.Kind == syntax.PartCall && idx == 0
		if isTarget || isCallee && part.Kind == syntax.PartMember {
			before = append(before, part.Parts...)
			continue
		}
		before = append(before, part)
	}
	return before
}

func hasEffect(part syntax.Part) bool {
	switch part.Kind {
	case syntax.PartCall, syntax.PartStep, syntax.PartAssign:
		return true
	case syntax.PartOther, syntax.PartFixed, syntax.PartChoice:
		return strings.Contains(part.Text, "(")
	}
	return part.Name == "await" || part.Name == "<-" || slices.ContainsFunc(part.Parts, hasEffect)
}

func isStored(part syntax.Part) bool {
	return part.Kind == syntax.PartMember || part.Kind == syntax.PartIndex ||
		slices.ContainsFunc(part.Parts, isStored)
}
