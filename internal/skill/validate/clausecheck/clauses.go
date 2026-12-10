package clausecheck

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Clauses(idx *knowledge.Index) []string {
	problems := make([]string, 0, len(idx.Skills))
	for _, skill := range idx.Skills {
		problems = append(problems, clauseProblems(idx, skill)...)
	}
	return problems
}

func clauseProblems(idx *knowledge.Index, skill knowledge.Skill) []string {
	var problems []string
	for ruleID, names := range skill.ComposeClauses {
		if !idx.RuleExists(ruleID) {
			continue
		}
		if _, _, err := idx.ClauseSubset(ruleID, names); err != nil {
			problems = append(problems, fmt.Sprintf(
				"skill %q composes a clause of rule %q that does not resolve: %v",
				skill.ID, ruleID, err,
			))
		}
	}
	slices.Sort(problems)
	return problems
}
