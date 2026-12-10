package deps

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func backticked(body string) []string {
	var tokens []string
	parts := strings.Split(body, "`")
	// Odd parts sit between a pair of backticks.
	for pos := 1; pos < len(parts); pos += 2 {
		tokens = append(tokens, parts[pos])
	}
	return tokens
}

func Mentions(idx *knowledge.Index, id string) []string {
	var found []string
	for _, token := range backticked(idx.Body(knowledge.KindSkill, id)) {
		if token != id && idx.SkillExists(token) {
			found = append(found, token)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func Dangling(idx *knowledge.Index) []string {
	problems := make([]string, 0, len(idx.Skills))
	known := func(token string) bool {
		return idx.KnownSkill(token) || idx.WorkflowExists(token) ||
			idx.RuleExists(token) || idx.PatternExists(token)
	}
	for _, skill := range idx.Skills {
		problems = append(
			problems, danglingIn(skill.ID, idx.Body(knowledge.KindSkill, skill.ID), known)...,
		)
	}
	return problems
}

func danglingIn(id, body string, known func(string) bool) []string {
	var problems []string
	for _, chunk := range strings.Split(body, "ee `")[1:] {
		token, _, closed := strings.Cut(chunk, "`")
		if closed && !known(token) {
			problems = append(problems, fmt.Sprintf(
				"skill %q points to %q, which is no skill, rule, pattern or workflow", id, token,
			))
		}
	}
	return problems
}
