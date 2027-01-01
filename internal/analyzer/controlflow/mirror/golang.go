package mirror

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (pair side) goForm() string {
	if pair.role == RoleValue {
		return pair.goValue()
	}
	if pair.usesBinds() {
		return ""
	}
	switch pair.role {
	case RoleTarget:
		return pair.goTarget()
	case RoleChannel:
		return pair.goChannel()
	case RoleArgument:
		return pair.goItem()
	case RoleKey, RoleContainer, RoleObject:
		if pair.isMovable() {
			return pair.goExit()
		}
	}
	return ""
}

func (pair side) isMovable() bool {
	// Nothing that chooses through a variable or a pointer ties with the else, so only the exit does.
	switch pair.role {
	case RoleKey:
		return isReady(pair.then) && pair.isEager() && pair.isTypedKey()
	case RoleContainer:
		return pair.sharesType("map[")
	default:
		return pair.sharesType("*")
	}
}

func (pair side) goExit() string {
	exit := ""
	switch pair.Leave {
	case syntax.ExitLoop:
		exit = "continue"
	case syntax.ExitReturn:
		exit = "return"
	default:
		return ""
	}
	return "end the if with " + exit + " and leave the else body after it"
}

func (pair side) goTarget() string {
	then, other := pair.then, pair.other
	if !isPath(then) || !isPath(other) || mentions(pair.Condition.Text, then.Text) ||
		mentions(pair.Condition.Text, other.Text) {
		return ""
	}
	// Two local counters read clearly with the else.
	isLoneAppend := len(pair.Then) == 1 && isAppend(pair.Then[0])
	areFields := then.Kind == syntax.PartMember && other.Kind == syntax.PartMember
	if !isLoneAppend && !areFields {
		return ""
	}
	return pair.goExit()
}

func (pair side) goChannel() string {
	if !isPath(pair.then) || !pair.isEager() {
		return ""
	}
	isLocal := func(part syntax.Part) bool { return pair.Types[part.Text] != "" }
	isMixed := isLocal(pair.then) && isLocal(pair.other) && !pair.sharesType("")
	if pair.mayMoveChannel(isLocal) || isMixed {
		return pair.goExit()
	}
	return fmt.Sprintf(
		"start with target := %s, a name new to the function, set target = %s inside the if, "+
			"and send to target once",
		pair.other.Text, pair.then.Text,
	)
}

func (pair side) goItem() string {
	// Only a literal that is itself the item cannot be boxed into an any parameter.
	write := pair.Then[0]
	if len(pair.Then) != 1 || !isAppend(write) {
		return ""
	}
	added := write.Parts[1]
	kind := map[string]string{"[]string": "string", "[]int": "int"}[pair.Types[write.Parts[0].Text]]
	if kind == "" || added.Name != "" || pair.then.Name != kind || pair.other.Name != kind {
		return ""
	}
	others := pair.Else[0].Parts[1].Parts
	for idx, item := range added.Parts[2:] {
		written := others[idx+2].Text
		if item.Text != written && (item.Text != pair.then.Text || written != pair.other.Text) {
			return ""
		}
	}
	return fmt.Sprintf(
		"name the item once: start it at %s, change it to %s inside the if, and append it once",
		quote(pair.other, "else"), quote(pair.then, "if"),
	)
}

func (pair side) goValue() string {
	write := pair.Then[0]
	if write.Kind != syntax.PartAssign || write.Name != "=" || write.Text == pair.Else[0].Text {
		return ""
	}
	target := write.Parts[0]
	if hasCall(target) || strings.Contains(target.Text, "\n") {
		return ""
	}
	isSingle := len(pair.changed()) == 1
	if isSingle && len(pair.Binds) == 0 && pair.isBool() {
		return pair.goBool(target)
	}
	root := rootOf(target)
	if root.Kind != syntax.PartName || mentions(pair.Condition.Text, root.Text) ||
		pair.readsTarget() || pair.usesBinds() || pair.other.Kind != syntax.PartLiteral {
		return ""
	}
	if !isSingle {
		return pair.goExit()
	}
	return pair.goStart(target)
}

func (pair side) goStart(target syntax.Part) string {
	if pair.takesDefault(target) && !mentions(pair.Init, rootOf(target).Text) {
		return fmt.Sprintf(
			"set %s = %s before the if and keep only %s = %s inside it",
			target.Text, quote(pair.other, "else"), target.Text, quote(pair.then, "if"),
		)
	}
	if pair.isFieldText(target) {
		return fmt.Sprintf(
			"start a local of that type at %s, change it to %s inside the if, and write %s once",
			quote(pair.other, "else"), quote(pair.then, "if"), target.Text,
		)
	}
	return pair.goExit()
}

func (pair side) takesDefault(target syntax.Part) bool {
	// A byte or a boolean default costs more than the else, and so may a number of unknown width.
	written, isLocal := pair.Types[target.Text]
	if target.Kind != syntax.PartName || !isLocal {
		return false
	}
	switch pair.other.Name {
	case "string":
		return true
	case "int", "float":
		return slices.Contains(
			[]string{"int", "int32", "int64", "uint", "uint32", "uint64", "float64"}, written,
		)
	}
	return false
}

func (pair side) isFieldText(target syntax.Part) bool {
	isStored := target.Kind == syntax.PartMember || target.Kind == syntax.PartIndex
	return isStored && pair.then.Name == "string" && pair.other.Name == "string" &&
		pair.then.Kind == syntax.PartLiteral
}
