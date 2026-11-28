package knowledge

import (
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"maps"
	"slices"
	"strings"
)

var (
	errUnknownSkill   = errors.New("unknown skill")
	errDuplicateSkill = errors.New("duplicate skill sidecar")
)

func newIndex() *Index {
	return &Index{bodies: map[string]string{}, summaries: map[string]string{}}
}

type kindPresence int

const (
	kindsRequired kindPresence = iota
	kindsOptional
)

func loadKinds(standards fs.FS, idx *Index, presence kindPresence) error {
	optional := presence == kindsOptional
	kindLoaders := []struct {
		kind Kind
		load func(fs.FS) error
	}{
		{KindRule, func(fsys fs.FS) error {
			return readKind(fsys, KindRule, kindSink[Rule]{
				byID: &idx.rules, optional: optional,
				bodies: idx.bodies, summaries: idx.summaries, idOf: ruleID,
			})
		}},
		{KindPattern, func(fsys fs.FS) error {
			return readKind(fsys, KindPattern, kindSink[Pattern]{
				byID: &idx.patterns, optional: optional,
				bodies: idx.bodies, summaries: idx.summaries, idOf: patternID,
			})
		}},
		{KindWorkflow, func(fsys fs.FS) error {
			return readKind(fsys, KindWorkflow, kindSink[Workflow]{
				byID: &idx.workflows, optional: optional,
				bodies: idx.bodies, summaries: idx.summaries, idOf: workflowID,
			})
		}},
	}
	for _, loader := range kindLoaders {
		if err := loader.load(standards); err != nil {
			return fmt.Errorf("load %s: %w", loader.kind, err)
		}
	}
	return nil
}

func readOverlayIndex(standards fs.FS) (*Index, error) {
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
	for reference := range overlay.references.All() {
		idx.references.Add(reference.ID, reference)
	}
	maps.Copy(idx.bodies, overlay.bodies)
	maps.Copy(idx.summaries, overlay.summaries)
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
