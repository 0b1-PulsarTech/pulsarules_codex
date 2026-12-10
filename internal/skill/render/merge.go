package render

import (
	"errors"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render/checkedby"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type sectionSpec struct{ Key, Heading string }

func canonicalSections() []sectionSpec {
	return []sectionSpec{
		{"when", "When this applies"},
		{"catalog", "The catalog"},
		{"must", "Must"},
		{"recipe", "Recipe"},
		{"approved", "Approved patterns and where they appear"},
		{"rejected", "Rejected anti-patterns (and the rule each breaks)"},
		{"examples", "Examples"},
		{"forbidden", "Forbidden"},
		{"validation", "Validation checklist"},
		// Outputs render last: they summarize the payoff of everything above.
		{"outputs", "Expected outputs"},
	}
}

func SectionKeys() []string {
	keys := make([]string, 0, len(canonicalSections()))
	for _, canonical := range canonicalSections() {
		keys = append(keys, canonical.Key)
	}
	return keys
}

type contribution struct {
	Name string
	Body string
}

type mergedSection struct {
	Heading string
	Items   []contribution
}

type composition struct {
	owner    string
	rules    []string
	clauses  map[string][]string
	patterns []string
	checked  checkedby.Scope
}

func skillSources(
	parser *bodyParser,
	idx *knowledge.Index,
	skill knowledge.Skill,
	lookup checkedby.AnalyzerLanguages,
) ([]source, error) {
	return mergeSources(parser, idx, composition{
		owner: fmt.Sprintf("skill %q", skill.ID),
		rules: skill.ComposeRules, clauses: skill.ComposeClauses,
		patterns: skill.ComposePatterns,
		checked:  checkedby.Scope{Languages: skill.Languages, Lookup: lookup},
	})
}

func mergeSources(
	parser *bodyParser, idx *knowledge.Index, from composition,
) ([]source, error) {
	var sources []source
	for entry := range composed(idx, from.rules, from.patterns) {
		if !entry.Found {
			return nil, fmt.Errorf(
				"%w: %s composes unknown %s %q",
				ErrUnknownComposition, from.owner, entry.Label, entry.ID,
			)
		}
		body, anchors, err := entryBody(idx, entry, from.clauses[entry.ID])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", from.owner, err)
		}
		sections, err := parser.sections(body)
		if err != nil {
			return nil, fmt.Errorf("%s %q: %w", entry.Kind, entry.ID, err)
		}
		if rule, found := idx.Rule(entry.ID); found && entry.Kind == knowledge.KindRule {
			sections["must"] = checkedby.Annotate(sections["must"], rule, anchors, from.checked)
		}
		sources = append(sources, source{name: entry.Name, sections: sections})
	}
	return sources, nil
}

func normativeSectionKeys() []string {
	return []string{"must", "forbidden", "validation"}
}

type source struct {
	name     string
	sections map[string]string
}

func mergeSections(sources []source) []mergedSection {
	var merged []mergedSection
	seen := map[string]bool{}
	for _, canonical := range canonicalSections() {
		var items []contribution
		for _, src := range sources {
			if body := dropRepeats(src.sections[canonical.Key], seen); body != "" {
				items = append(items, contribution{Name: src.name, Body: body})
			}
		}
		if len(items) > 0 {
			merged = append(merged, mergedSection{Heading: canonical.Heading, Items: items})
		}
	}
	return merged
}

func entryBody(idx *knowledge.Index, entry member, names []string) (string, []string, error) {
	if len(names) == 0 {
		return idx.Body(entry.Kind, entry.ID), idx.Anchors(entry.ID), nil
	}
	return idx.ClauseSubset(entry.ID, names)
}

var ErrUnknownComposition = errors.New("unknown composition")

func HasNormativeSection(idx *knowledge.Index, skill knowledge.Skill) (bool, error) {
	sources, err := skillSources(newBodyParser(), idx, skill, nil)
	if err != nil {
		return false, fmt.Errorf("skill %q: %w", skill.ID, err)
	}
	for _, key := range normativeSectionKeys() {
		for _, src := range sources {
			if src.sections[key] != "" {
				return true, nil
			}
		}
	}
	return false, nil
}
