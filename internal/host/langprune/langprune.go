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
}

func (sel Selection) Deselected(id string) bool {
	// An unknown language set selects everything, and a skill named by the caller stays.
	if sel.Languages.Empty() || slices.Contains(sel.IDs, id) {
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
