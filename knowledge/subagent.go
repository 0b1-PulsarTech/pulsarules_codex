package knowledge

import "slices"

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
	PreloadSkills   []string       `yaml:"preload_skills,omitempty"`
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
