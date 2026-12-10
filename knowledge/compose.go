package knowledge

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

func (skill *Skill) splitClauseRefs() error {
	if !slices.ContainsFunc(skill.ComposeRules, func(ref string) bool {
		return strings.Contains(ref, "#")
	}) {
		return nil
	}
	whole := map[string]bool{}
	skill.ComposeClauses = map[string][]string{}
	var rules []string
	for _, ref := range skill.ComposeRules {
		id, list, isSubset := strings.Cut(ref, "#")
		if id == "" || isSubset && list == "" {
			return fmt.Errorf("skill %q composes malformed rule reference %q", skill.ID, ref)
		}
		if !slices.Contains(rules, id) {
			rules = append(rules, id)
		}
		if !isSubset {
			whole[id] = true
			continue
		}
		for name := range strings.SplitSeq(list, ",") {
			if name == "" || slices.Contains(skill.ComposeClauses[id], name) {
				return fmt.Errorf(
					"skill %q lists clause %q of %q twice or empty", skill.ID, name, id,
				)
			}
			skill.ComposeClauses[id] = append(skill.ComposeClauses[id], name)
		}
	}
	for id := range whole {
		if len(skill.ComposeClauses[id]) > 0 {
			return fmt.Errorf("skill %q composes rule %q whole and by clause", skill.ID, id)
		}
	}
	skill.ComposeRules = rules
	return nil
}

type familyRule struct {
	base   family.Base
	member family.Member
}

var ErrNotFamilyRule = errors.New("rule has no named clauses")

func (idx *Index) ClauseSubset(ruleID string, names []string) (string, []string, error) {
	have, ok := idx.familyRules[ruleID]
	if !ok {
		return "", nil, fmt.Errorf("%w: %q", ErrNotFamilyRule, ruleID)
	}
	rendered, ids, err := family.Subset(have.base, have.member, names)
	if err != nil {
		return "", nil, err
	}
	return rendered.Body, ids, nil
}

type SkillOverride struct {
	ComposeRules    []string `yaml:"compose_rules,omitempty"`
	ComposePatterns []string `yaml:"compose_patterns,omitempty"`
}

func (override SkillOverride) Apply(skill *Skill) {
	if override.ComposeRules != nil {
		skill.ComposeRules = override.ComposeRules
		skill.ComposeClauses = nil
	}
	if override.ComposePatterns != nil {
		skill.ComposePatterns = override.ComposePatterns
	}
}

func (idx *Index) addMember(fam family.Family, member family.Member) error {
	kind, id, err := idx.registerMember(fam.Name, member)
	if err != nil {
		return err
	}
	if kind == KindRule {
		idx.familyRules[id] = familyRule{base: fam.Base, member: member}
	}
	key := kind.key(id)
	idx.bodies[key], idx.offsets[key] = member.Rendered.Body, 0
	idx.summaries[key] = firstBlockquote(member.Rendered.Body)
	idx.origins[key] = member.Rendered.Origins
	idx.anchors[key] = family.NumberedIDs(member.Resolved)
	return nil
}

func (idx *Index) registerMember(name string, member family.Member) (Kind, string, error) {
	var (
		id    string
		added bool
	)
	kind := KindRule
	if member.IsPattern() {
		var pattern Pattern
		if err := safeyaml.Unmarshal(member.Meta, &pattern); err != nil {
			return kind, "", fmt.Errorf("parse %q: %w", member.Doc.Path, err)
		}
		kind, id = KindPattern, pattern.ID
		added = idx.patterns.Add(id, patternWithPath(pattern, member.Target))
	} else {
		var rule Rule
		if err := safeyaml.Unmarshal(member.Meta, &rule); err != nil {
			return kind, "", fmt.Errorf("parse %q: %w", member.Doc.Path, err)
		}
		id = rule.ID
		added = idx.rules.Add(id, ruleWithPath(rule, member.Target))
	}
	if !added {
		return kind, id, fmt.Errorf("duplicate %s id %q (family %q)", kind, id, name)
	}
	return kind, id, nil
}
