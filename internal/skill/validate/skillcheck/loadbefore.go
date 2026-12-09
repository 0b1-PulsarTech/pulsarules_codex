package skillcheck

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func LoadBefore(idx *knowledge.Index) []string {
	var problems []string
	for _, skill := range idx.Skills {
		if err := skill.LoadBefore.Check(); err != nil {
			problems = append(problems, fmt.Sprintf("skill %q load_before: %v", skill.ID, err))
		}
	}
	return problems
}
