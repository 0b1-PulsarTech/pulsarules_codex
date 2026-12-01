package agentcheck

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntaxreport"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func hostBuiltinAgents() []string {
	return []string{
		"general-purpose", "explore", "plan", "statusline-setup", "claude-code-guide",
		"default", "worker", "explorer",
		"build", "general",
	}
}

func agentIdentity(agent knowledge.Subagent) []string {
	var problems []string
	report := func(format string, args ...any) {
		problems = append(
			problems,
			fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...),
		)
	}
	stem := strings.TrimSuffix(agent.Path[strings.LastIndex(agent.Path, "/")+1:], ".md")
	if agent.ID != stem {
		report("id does not match file name %q", stem)
	}
	if !validID(agent.ID) {
		report("id must start with a-z and use only a-z, 0-9 and - (2 to 48 chars)")
	}
	if slices.Contains(hostBuiltinAgents(), strings.ToLower(agent.ID)) {
		report("id collides with a host built-in agent")
	}
	if agent.Name == "" {
		report("has no name")
	}
	for _, problem := range descriptionProblems(agent.Description) {
		report("%s", problem)
	}
	return problems
}

func descriptionProblems(text string) []string {
	const maxDescriptionLen = 300

	var problems []string
	if text == "" {
		return []string{"has no description"}
	}
	if len(text) > maxDescriptionLen {
		problems = append(problems, fmt.Sprintf("description is over %d chars", maxDescriptionLen))
	}
	if strings.ContainsAny(text, "\r\n") {
		problems = append(problems, "description must be one line")
	}
	// A raw control character would need escaping in the Codex TOML string.
	if strings.ContainsFunc(text, func(char rune) bool {
		return unicode.IsControl(char) && char != '\r' && char != '\n'
	}) {
		problems = append(problems, "description must not contain a control character")
	}
	if strings.ContainsFunc(text, func(char rune) bool { return char > unicode.MaxASCII }) {
		problems = append(problems, "description must be ASCII")
	}
	if strings.ContainsAny(text, "\"\\") {
		problems = append(problems, "description must not contain a quote or backslash")
	}
	return problems
}

func agentEnums(agent knowledge.Subagent) []string {
	var problems []string
	report := func(format string, args ...any) {
		problems = append(
			problems,
			fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...),
		)
	}
	tiers := []knowledge.SubagentTier{
		knowledge.TierFast,
		knowledge.TierStandard,
		knowledge.TierDeep,
	}
	if !slices.Contains(tiers, agent.Tier) {
		report("has tier %q, want fast, standard or deep", agent.Tier)
	}
	accesses := []knowledge.SubagentAccess{
		knowledge.AccessReadOnly, knowledge.AccessWriter,
		knowledge.AccessTestsOnly, knowledge.AccessPlanFile,
	}
	if !slices.Contains(accesses, agent.Access) {
		report("has access %q, want read-only, writer, tests-only or plan-file", agent.Access)
	}
	for _, tool := range agent.DenyTools {
		if tool != "shell" && tool != "web" {
			report("has deny_tools %q, want shell or web", tool)
		}
	}
	known := map[string]bool{}
	for _, id := range syntaxreport.Languages() {
		known[string(id)] = true
	}
	for _, lang := range agent.Languages {
		if !known[lang] {
			report("has language %q that no syntax provider knows", lang)
		}
	}
	return problems
}

func agentSkills(idx *knowledge.Index, agent knowledge.Subagent) []string {
	const maxPreloads = 3

	var problems []string
	for _, id := range agent.Skills() {
		if !idx.SkillExists(id) {
			problems = append(
				problems,
				fmt.Sprintf("subagent %q references unknown skill %q", agent.ID, id),
			)
		}
	}
	// Only authored preloads count: role preloads are resolved at install from the languages.
	if len(agent.PreloadSkills) > maxPreloads {
		problems = append(problems, fmt.Sprintf(
			"subagent %q preloads %d skills, at most %d",
			agent.ID,
			len(agent.PreloadSkills),
			maxPreloads,
		))
	}
	for _, role := range agent.PreloadRoles {
		if !knowledge.ValidRole(role) {
			problems = append(problems, fmt.Sprintf(
				"subagent %q has preload_roles %q, want navigation or style", agent.ID, role,
			))
		}
	}
	if slices.Contains(agent.PreloadSkills, knowledge.RouterSkillID) {
		problems = append(problems, fmt.Sprintf(
			"subagent %q preloads %s: it renders against the installed set, load it instead",
			agent.ID, knowledge.RouterSkillID,
		))
	}
	return problems
}

func validID(id string) bool {
	const maxIDLen = 48

	if len(id) < 2 || len(id) > maxIDLen || id[0] < 'a' || id[0] > 'z' {
		return false
	}
	return !strings.ContainsFunc(id, func(char rune) bool {
		return (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-'
	})
}
