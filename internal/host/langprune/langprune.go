package langprune

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Selection struct {
	Index     *knowledge.Index
	Languages detect.Set
	IDs       []string
	// NeutralOnly selects the language-free skills: no language set means none, not every.
	Neutral bool
}

func (sel Selection) Deselected(id string) bool {
	if slices.Contains(sel.IDs, id) {
		return false
	}
	if sel.Neutral {
		skill, ok := sel.Index.Skill(id)
		return ok && len(skill.Languages) > 0
	}
	// An unknown language set selects everything.
	if sel.Languages.Empty() {
		return false
	}
	return sel.Index.SkillExists(id) && !sel.Index.Fits(id, sel.Languages.Strings()...)
}

func (sel Selection) KeptHint(kept []string) string {
	if len(kept) == 0 {
		return ""
	}
	return "detected languages (" + strings.Join(sel.Languages.Strings(), ", ") +
		") are a guess, so these installed skills of other languages were kept: " +
		strings.Join(kept, ", ") + "; pass --languages, or set languages: or language_depth " +
		"in .pulsarules.yaml, to prune them"
}
