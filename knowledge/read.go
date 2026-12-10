package knowledge

import (
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

var (
	errUnknownSkill   = errors.New("unknown skill")
	errDuplicateSkill = errors.New("duplicate skill sidecar")
)

func newIndex() *Index {
	return &Index{
		bodies:      map[string]string{},
		summaries:   map[string]string{},
		offsets:     map[string]int{},
		origins:     map[string][]family.Origin{},
		anchors:     map[string][]string{},
		familyRules: map[string]familyRule{},
	}
}

func readOverlayIndex(standards fs.FS) (*Index, error) {
	if _, err := fs.Stat(standards, family.Dir); err == nil {
		return nil, errors.New("overlays may not carry families: add plain rules instead")
	}
	idx, err := readIndex(standards, kindsOptional)
	if err != nil {
		return nil, err
	}
	router := idx.Router
	if len(idx.Profiles) > 0 || len(router.Order) > 0 || router.Baseline.hasEntries() {
		return nil, errors.New(
			"overlays may only add dispatch rows: drop profiles and router baseline or order",
		)
	}
	return idx, nil
}

func readIndex(standards fs.FS, presence kindPresence) (*Index, error) {
	idx := newIndex()
	if err := loadKinds(standards, idx, presence); err != nil {
		return nil, err
	}
	if err := readFamilies(standards, idx); err != nil {
		return nil, fmt.Errorf("load families: %w", err)
	}
	if err := readSkills(standards, idx); err != nil {
		return nil, err
	}
	if err := readSkillSidecars(standards, idx); err != nil {
		return nil, fmt.Errorf("load skill sidecars: %w", err)
	}
	if err := readReferences(standards, idx); err != nil {
		return nil, fmt.Errorf("load references: %w", err)
	}
	if err := readProfiles(standards, idx); err != nil {
		return nil, fmt.Errorf("load profiles: %w", err)
	}
	if err := readRouter(standards, idx); err != nil {
		return nil, fmt.Errorf("load router: %w", err)
	}
	idx.publish()
	return idx, nil
}

func readFamilies(standards fs.FS, idx *Index) error {
	families, err := family.Read(standards, splitFrontmatter)
	if err != nil {
		return err
	}
	for _, fam := range families {
		for _, member := range fam.Members {
			if err = idx.addMember(fam.Name, member); err != nil {
				return err
			}
			idx.familyRules[member.ID] = familyRule{base: fam.Base, member: member}
		}
		idx.Families = append(idx.Families, fam)
	}
	return nil
}

func (idx *Index) Merge(overlay *Index) error {
	if err := idx.firstClash(overlay); err != nil {
		return err
	}
	for _, rule := range overlay.Rules {
		idx.rules.Add(rule.ID, rule)
	}
	for _, pattern := range overlay.Patterns {
		idx.patterns.Add(pattern.ID, pattern)
	}
	for _, workflow := range overlay.Workflows {
		idx.workflows.Add(workflow.ID, workflow)
	}
	for _, skill := range overlay.Skills {
		idx.skills.Add(skill.ID, skill)
	}
	for _, agent := range overlay.Subagents {
		idx.subagents.Add(agent.ID, agent)
	}
	for reference := range overlay.references.All() {
		idx.references.Add(reference.ID, reference)
	}
	maps.Copy(idx.bodies, overlay.bodies)
	maps.Copy(idx.summaries, overlay.summaries)
	maps.Copy(idx.offsets, overlay.offsets)
	maps.Copy(idx.anchors, overlay.anchors)
	idx.Router.Dispatch = append(idx.Router.Dispatch, overlay.Router.Dispatch...)
	idx.publish()
	return nil
}

func (idx *Index) firstClash(overlay *Index) error {
	// Compared lower-cased: on a case-insensitive filesystem the two render to one path.
	clashes := []struct {
		kind     string
		incoming []string
		existing []string
	}{
		{"rule", ids(overlay.Rules, ruleID), ids(idx.Rules, ruleID)},
		{"pattern", ids(overlay.Patterns, patternID), ids(idx.Patterns, patternID)},
		{"workflow", ids(overlay.Workflows, workflowID), ids(idx.Workflows, workflowID)},
		{"skill", ids(overlay.Skills, skillID), ids(idx.Skills, skillID)},
		{"subagent", ids(overlay.Subagents, subagentID), ids(idx.Subagents, subagentID)},
		{
			"reference",
			slices.Collect(referenceIDs(overlay)),
			slices.Collect(referenceIDs(idx)),
		},
	}
	for _, check := range clashes {
		taken := map[string]bool{}
		for _, id := range check.existing {
			taken[strings.ToLower(id)] = true
		}
		for _, id := range check.incoming {
			if taken[strings.ToLower(id)] {
				return fmt.Errorf(
					"overlay duplicate %s id %q: an overlay never shadows a public item",
					check.kind, id,
				)
			}
		}
	}
	return nil
}

func skillID(skill Skill) string { return skill.ID }

func referenceIDs(idx *Index) iter.Seq[string] {
	return func(yield func(string) bool) {
		for reference := range idx.references.All() {
			if !yield(reference.ID) {
				return
			}
		}
	}
}

func ids[Item any](items []Item, idOf func(Item) string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, item := range items {
			if !yield(idOf(item)) {
				return
			}
		}
	})
}
