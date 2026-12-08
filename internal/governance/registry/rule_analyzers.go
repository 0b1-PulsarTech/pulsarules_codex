package registry

import (
	"fmt"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/clause"
)

func RuleAnalyzersCheck(idx *knowledge.Index) []string {
	ids := specIDs()
	known := make(map[string]bool, len(ids))
	for _, id := range ids {
		known[id] = true
	}

	problems := make([]string, 0, len(idx.Rules))
	for _, rule := range idx.Rules {
		for _, ref := range rule.Analyzers {
			if !known[ref] {
				problems = append(
					problems,
					fmt.Sprintf("rule %q declares unknown analyzer %q", rule.ID, ref),
				)
			}
		}
		problems = append(problems, enforcedByProblems(idx, rule, known)...)
	}
	return problems
}

func judgmentProblems(rule knowledge.Rule, anchors map[string]bool) []string {
	var problems []string
	for _, anchor := range rule.Judgment {
		if !anchors[anchor] {
			problems = append(problems, fmt.Sprintf(
				"rule %q judgment names unknown clause %q", rule.ID, anchor,
			))
		}
		if len(rule.EnforcedBy[anchor]) > 0 {
			problems = append(problems, fmt.Sprintf(
				"rule %q clause %q is both enforced_by and judgment", rule.ID, anchor,
			))
		}
	}
	return problems
}

func enforcedByProblems(idx *knowledge.Index, rule knowledge.Rule, known map[string]bool) []string {
	var problems []string
	anchors := map[string]bool{}
	for _, item := range clause.Of(idx, rule.ID) {
		anchors[item.Anchor] = true
	}
	problems = append(problems, judgmentProblems(rule, anchors)...)
	for _, anchor := range slices.Sorted(maps.Keys(rule.EnforcedBy)) {
		if !anchors[anchor] {
			problems = append(problems, fmt.Sprintf(
				"rule %q enforced_by names unknown clause %q", rule.ID, anchor,
			))
		}
		for _, ref := range rule.EnforcedBy[anchor] {
			if !known[ref] {
				problems = append(problems, fmt.Sprintf(
					"rule %q enforced_by %q names unknown analyzer %q", rule.ID, anchor, ref,
				))
			}
		}
	}
	return problems
}
