package knowledge

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/loadbefore"
)

type Rule struct {
	ID                  string              `yaml:"id"`
	Name                string              `yaml:"name"`
	Description         string              `yaml:"description"`
	Tags                []string            `yaml:"tags,omitempty"`
	Dependencies        []string            `yaml:"dependencies,omitempty"`
	Linters             []string            `yaml:"linters,omitempty"`
	Analyzers           []string            `yaml:"analyzers,omitempty"`
	EnforcedBy          map[string][]string `yaml:"enforced_by,omitempty"`
	Judgment            []string            `yaml:"judgment,omitempty"`
	References          []string            `yaml:"references,omitempty"`
	GoCounterpart       string              `yaml:"go_counterpart,omitempty"`
	GoCounterpartReason string              `yaml:"go_counterpart_reason,omitempty"`
	Path                string              `yaml:"-"`
}

func (rule Rule) FitsLanguages(known map[string]bool, languages []string) bool {
	if len(languages) == 0 {
		return true
	}
	tagged := false
	for _, tag := range rule.Tags {
		if !known[tag] {
			continue
		}
		tagged = true
		if slices.Contains(languages, tag) {
			return true
		}
	}
	return !tagged
}

func ruleWithPath(rule Rule, path string) Rule {
	rule.Path = path
	return rule
}

func patternWithPath(pattern Pattern, path string) Pattern {
	pattern.Path = path
	return pattern
}

type Pattern struct {
	ID           string   `yaml:"id"`
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	Tags         []string `yaml:"tags,omitempty"`
	Dependencies []string `yaml:"dependencies,omitempty"`
	Composes     []string `yaml:"composes,omitempty"`
	References   []string `yaml:"references,omitempty"`
	Path         string   `yaml:"-"`
}

type Reference struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	URL   string `yaml:"url"`
	Note  string `yaml:"note,omitempty"`
}

type Workflow struct {
	ID               string   `yaml:"id"`
	Name             string   `yaml:"name"`
	Description      string   `yaml:"description"`
	Tags             []string `yaml:"tags,omitempty"`
	Steps            []string `yaml:"steps,omitempty"`
	ComposesRules    []string `yaml:"composes_rules,omitempty"`
	ComposesPatterns []string `yaml:"composes_patterns,omitempty"`
}

type Skill struct {
	ID               string          `yaml:"id"`
	Name             string          `yaml:"name"`
	Description      string          `yaml:"description"`
	Triggers         []string        `yaml:"triggers,omitempty"`
	AlwaysLoad       bool            `yaml:"always_load"`
	Order            int             `yaml:"order"`
	Languages        []string        `yaml:"languages,omitempty"`
	Role             string          `yaml:"role,omitempty"`
	Binary           string          `yaml:"binary,omitempty"`
	ReferenceArgs    []string        `yaml:"reference_args,omitempty"`
	ComposeRules     []string        `yaml:"compose_rules,omitempty"`
	ComposePatterns  []string        `yaml:"compose_patterns,omitempty"`
	ComposeWorkflows []string        `yaml:"compose_workflows,omitempty"`
	ComposeSkills    []string        `yaml:"compose_skills,omitempty"`
	NoMerge          bool            `yaml:"no_merge,omitempty"`
	LoadBefore       loadbefore.Spec `yaml:"load_before,omitempty"`
	Digest           []string        `yaml:"digest,omitempty"`
}

func (skill Skill) Merged() bool { return !skill.NoMerge }

type skillsFile struct {
	Skills    []Skill `yaml:"skills"`
	Generated []Skill `yaml:"generated_skills,omitempty"`
}

type SkillOverride struct {
	ComposeRules    []string `yaml:"compose_rules,omitempty"`
	ComposePatterns []string `yaml:"compose_patterns,omitempty"`
}

func (override SkillOverride) Apply(skill *Skill) {
	if override.ComposeRules != nil {
		skill.ComposeRules = override.ComposeRules
	}
	if override.ComposePatterns != nil {
		skill.ComposePatterns = override.ComposePatterns
	}
}

type Profile struct {
	ID          string                   `yaml:"id"`
	Axis        string                   `yaml:"axis"`
	Description string                   `yaml:"description"`
	Overrides   map[string]SkillOverride `yaml:"overrides,omitempty"`
}

type profilesFile struct {
	Profiles []Profile `yaml:"profiles"`
}

type RouterBaselineEntry struct {
	Skill string `yaml:"skill"`
	Note  string `yaml:"note"`
}

type RouterBaseline struct {
	Always      []RouterBaselineEntry `yaml:"always"`
	CommitLast  []RouterBaselineEntry `yaml:"commit_last"`
	Conditional []RouterBaselineEntry `yaml:"conditional"`
}

func (baseline RouterBaseline) hasEntries() bool {
	return len(baseline.Always)+len(baseline.CommitLast)+len(baseline.Conditional) > 0
}

type RouterDispatchRow struct {
	Signal string   `yaml:"signal"`
	Skills []string `yaml:"skills"`
	Note   string   `yaml:"note,omitempty"`
}

type RouterOrderStep struct {
	Skills []string `yaml:"skills"`
	Note   string   `yaml:"note"`
}

type RouterSpec struct {
	Baseline RouterBaseline      `yaml:"baseline"`
	Dispatch []RouterDispatchRow `yaml:"dispatch"`
	Order    []RouterOrderStep   `yaml:"order"`
}

type routerFile struct {
	Router RouterSpec `yaml:"router"`
}

type Kind string

const (
	KindRule     Kind = "rules"
	KindPattern  Kind = "patterns"
	KindWorkflow Kind = "workflows"
	KindSkill    Kind = "skills"
	KindSubagent Kind = "subagents"
)

const RouterSkillID = "project-router"

func (kind Kind) key(id string) string { return string(kind) + ":" + id }
