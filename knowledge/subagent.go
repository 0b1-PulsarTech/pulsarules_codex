package knowledge

import (
	"cmp"
	"slices"
)

const (
	RoleNavigation = "navigation"
	RoleStyle      = "style"
)

const MCPAll = "*"

func ValidRole(role string) bool { return role == RoleNavigation || role == RoleStyle }

type SubagentTier string

const (
	TierFast     SubagentTier = "fast"
	TierStandard SubagentTier = "standard"
	TierDeep     SubagentTier = "deep"
)

type SubagentAccess string

const (
	AccessReadOnly  SubagentAccess = "read-only"
	AccessWriter    SubagentAccess = "writer"
	AccessTestsOnly SubagentAccess = "tests-only"
	AccessPlanFile  SubagentAccess = "plan-file"
)

type Subagent struct {
	ID              string         `yaml:"id"`
	Name            string         `yaml:"name"`
	Description     string         `yaml:"description"`
	Tier            SubagentTier   `yaml:"tier"`
	Access          SubagentAccess `yaml:"access"`
	DenyTools       []string       `yaml:"deny_tools,omitempty"`
	MCP             []string       `yaml:"mcp"`
	UnusedMCP       []string       `yaml:"-"`
	PreloadSkills   []string       `yaml:"preload_skills,omitempty"`
	PreloadRoles    []string       `yaml:"preload_roles,omitempty"`
	LoadSkills      []string       `yaml:"load_skills,omitempty"`
	ComposeRules    []string       `yaml:"compose_rules,omitempty"`
	ComposePatterns []string       `yaml:"compose_patterns,omitempty"`
	Sections        []string       `yaml:"sections,omitempty"`
	Languages       []string       `yaml:"languages,omitempty"`
	Order           int            `yaml:"order"`
	Path            string         `yaml:"-"`
}

func (agent Subagent) Skills() []string {
	var union []string
	for _, id := range slices.Concat(agent.PreloadSkills, agent.LoadSkills) {
		if !slices.Contains(union, id) {
			union = append(union, id)
		}
	}
	return union
}

func (agent Subagent) AllowsMCP(server string) bool {
	return slices.Contains(agent.MCP, MCPAll) || slices.Contains(agent.MCP, server)
}

func (idx *Index) KnownSkill(id string) bool {
	return idx.SkillExists(id) || slices.ContainsFunc(idx.Generated, func(skill Skill) bool {
		return skill.ID == id
	})
}

func (idx *Index) Preloads(
	agent Subagent, languages []string, installed func(string) bool,
) []string {
	ids := slices.Clone(agent.PreloadSkills)
	candidates := slices.Concat(idx.Skills, idx.Generated)
	slices.SortFunc(candidates, func(left, right Skill) int {
		return cmp.Or(cmp.Compare(left.Order, right.Order), cmp.Compare(left.ID, right.ID))
	})
	for _, skill := range candidates {
		if slices.Contains(ids, skill.ID) || !slices.Contains(agent.PreloadRoles, skill.Role) {
			continue
		}
		if fitsAny(skill.Languages, languages) && (installed == nil || installed(skill.ID)) {
			ids = append(ids, skill.ID)
		}
	}
	return ids
}

func fitsAny(own, languages []string) bool {
	// A skill with no languages is neutral, and an empty project set means every language.
	return len(own) == 0 || len(languages) == 0 ||
		slices.ContainsFunc(own, func(name string) bool { return slices.Contains(languages, name) })
}

func subagentWithPath(agent Subagent, path string) Subagent {
	agent.Path = path
	return agent
}

func buildRuleSkills(skills []Skill) map[string][]Skill {
	ordered := slices.Clone(skills)
	slices.SortStableFunc(ordered, func(left, right Skill) int {
		return cmp.Compare(left.Order, right.Order)
	})
	index := map[string][]Skill{}
	for _, skill := range ordered {
		for _, ruleID := range skill.ComposeRules {
			index[ruleID] = append(index[ruleID], skill)
		}
	}
	return index
}

func (idx *Index) SkillsForRule(ruleID, lang string, installed func(id string) bool) []string {
	var ids []string
	if installed == nil {
		return ids
	}
	for _, skill := range idx.ruleSkills[ruleID] {
		if !installed(skill.ID) {
			continue
		}
		if len(skill.Languages) == 0 || (lang != "" && slices.Contains(skill.Languages, lang)) {
			ids = append(ids, skill.ID)
		}
	}
	return ids
}
