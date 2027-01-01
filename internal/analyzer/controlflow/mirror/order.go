package mirror

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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

func hasEffect(part syntax.Part) bool {
	switch part.Kind {
	case syntax.PartCall, syntax.PartStep, syntax.PartAssign:
		return true
	case syntax.PartOther, syntax.PartFixed, syntax.PartChoice:
		return strings.Contains(part.Text, "(")
	}
	return part.Name == "await" || part.Name == "<-" || slices.ContainsFunc(part.Parts, hasEffect)
}
