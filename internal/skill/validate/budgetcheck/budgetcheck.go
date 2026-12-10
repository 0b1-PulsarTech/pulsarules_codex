package budgetcheck

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const maxBytes = 16 * 1024

type renderFunc func(*knowledge.Index, knowledge.Skill) (string, error)

type oversize struct {
	id    string
	bytes int
}

func Skills(rnd *render.Renderer) func(*knowledge.Index) []string {
	return func(idx *knowledge.Index) []string {
		return overBudget(idx, func(idx *knowledge.Index, skill knowledge.Skill) (string, error) {
			return rnd.RenderSkill(idx, skill, nil)
		})
	}
}

func overBudget(idx *knowledge.Index, renderSkill renderFunc) []string {
	var over []oversize
	for _, skill := range idx.Skills {
		body, err := renderSkill(idx, skill)
		if err == nil && len(body) > maxBytes {
			over = append(over, oversize{id: skill.ID, bytes: len(body)})
		}
	}
	slices.SortFunc(over, func(left, right oversize) int {
		return cmp.Or(cmp.Compare(right.bytes, left.bytes), cmp.Compare(left.id, right.id))
	})
	warnings := make([]string, 0, len(over))
	for _, item := range over {
		warnings = append(warnings, fmt.Sprintf(
			"skill %q renders %d bytes, %d over the %d-byte budget",
			item.id, item.bytes, item.bytes-maxBytes, maxBytes,
		))
	}
	return warnings
}
