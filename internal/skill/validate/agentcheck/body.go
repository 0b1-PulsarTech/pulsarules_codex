package agentcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func sectionKeys() []string {
	return []string{
		"when", "catalog", "must", "recipe", "approved", "rejected",
		"examples", "forbidden", "validation", "outputs",
	}
}

func hostNames() []string {
	return []string{
		"claude code",
		"codex",
		"opencode",
		"`write`",
		"`edit`",
		"`notebookedit`",
		"`agent`",
	}
}

func agentCompositions(idx *knowledge.Index, agent knowledge.Subagent) []string {
	var problems []string
	report := func(format string, args ...any) {
		problems = append(
			problems,
			fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...),
		)
	}
	for _, id := range agent.ComposeRules {
		if !idx.RuleExists(id) {
			report("composes unknown rule %q", id)
		}
	}
	for _, id := range agent.ComposePatterns {
		if !idx.PatternExists(id) {
			report("composes unknown pattern %q", id)
		}
	}
	for _, key := range agent.Sections {
		if !slices.Contains(sectionKeys(), key) {
			report("lists section %q, which is not a canonical section", key)
		}
	}
	return append(problems, sharedRuleProblems(idx, agent)...)
}

func sharedRuleProblems(idx *knowledge.Index, agent knowledge.Subagent) []string {
	const (
		contractRuleID = "subagent-contract"
		findingsRuleID = "review-findings"
	)

	var problems []string
	report := func(format string, args ...any) {
		problems = append(
			problems,
			fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...),
		)
	}
	// The shared rule lands with the public agent set; until it exists nothing can compose it.
	if idx.RuleExists(contractRuleID) && !slices.Contains(agent.ComposeRules, contractRuleID) {
		report("does not compose the %s rule", contractRuleID)
	}
	if slices.Contains(agent.ComposeRules, findingsRuleID) &&
		agent.Access != knowledge.AccessReadOnly {
		report("composes %s so its access must be read-only", findingsRuleID)
	}
	return problems
}

func agentBody(idx *knowledge.Index, agent knowledge.Subagent) []string {
	body := idx.Body(knowledge.KindSubagent, agent.ID)
	report := func(format string, args ...any) string {
		return fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...)
	}
	if strings.TrimSpace(body) == "" {
		return []string{report("has an empty body")}
	}
	var problems []string
	if !slices.Contains(strings.Split(body, "\n"), "## Return contract") {
		problems = append(problems, report("body has no %q heading", "## Return contract"))
	}
	lower := strings.ToLower(body)
	for _, name := range hostNames() {
		if strings.Contains(lower, name) {
			problems = append(
				problems,
				report("body names a host or host tool (%s); keep it host-neutral", name),
			)
		}
	}
	if agent.Access == knowledge.AccessReadOnly || agent.Access == knowledge.AccessPlanFile {
		problems = append(problems, gitImperatives(agent.ID, body)...)
	}
	return problems
}

func gitImperatives(id, body string) []string {
	var problems []string
	for line := range strings.SplitSeq(strings.ToLower(body), "\n") {
		for _, verb := range []string{"git commit", "git push"} {
			if strings.Contains(line, verb) && !isNegated(line) {
				problems = append(problems, fmt.Sprintf(
					"subagent %q body tells a non-writing agent to run %q", id, verb,
				))
			}
		}
	}
	return problems
}

func isNegated(line string) bool {
	return slices.ContainsFunc(
		[]string{"never", "do not", "must not", "forbidden", "no "},
		func(word string) bool { return strings.Contains(line, word) },
	)
}
