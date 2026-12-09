package registry

import (
	"fmt"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/checker"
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
			problems = append(problems, checkerRefProblems(rule, anchor, ref, known)...)
		}
	}
	return problems
}

func checkerRefProblems(
	rule knowledge.Rule, anchor, ref string, known map[string]bool,
) []string {
	analyzer, linter := checker.Split(ref)
	prefix := fmt.Sprintf("rule %q enforced_by %q", rule.ID, anchor)
	switch {
	case !known[analyzer]:
		return []string{fmt.Sprintf("%s names unknown analyzer %q", prefix, ref)}
	case analyzer != golangcilint.ID && linter != "":
		return []string{
			fmt.Sprintf("%s gives a linter to %q, not %s", prefix, analyzer, golangcilint.ID),
		}
	case analyzer == golangcilint.ID && linter == "":
		return []string{
			fmt.Sprintf("%s must name a linter as %q", prefix, golangcilint.ID+":<linter>"),
		}
	case linter != "" && !slices.Contains(rule.Linters, linter):
		return []string{fmt.Sprintf("%s names linter %q the rule does not list", prefix, linter)}
	}
	return nil
}
