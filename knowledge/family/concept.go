package family

import (
	"fmt"
	"strings"
	"unicode"
)

type Kind int

const (
	KindBase Kind = iota
	KindFact
	KindOverride
	KindNA
	KindSee
)

type role int

const (
	roleBase role = iota
	roleLang
)

type entry []sourceLine

type Concept struct {
	ID        string
	Line      int
	Kind      Kind
	Text      []sourceLine
	Why       []sourceLine
	Forbidden []entry
	Check     []entry
}

type labeled struct {
	label string
	lines []sourceLine
	line  int
}

func isKnownLabel(label string) bool {
	switch label {
	case "Fact", "Override", "Why", "N/A", "See", "Forbidden", "Check":
		return true
	}
	return false
}

func cutLabel(text string) (label, rest string, ok bool) {
	const maxLabelLength = 12

	idx := strings.Index(text, ":")
	if idx <= 0 || idx > maxLabelLength {
		return "", "", false
	}
	label = text[:idx]
	for pos, char := range label {
		if !unicode.IsLetter(char) && char != '/' || pos == 0 && !unicode.IsUpper(char) {
			return "", "", false
		}
	}
	return label, strings.TrimSpace(text[idx+1:]), true
}

func parseLabeled(path string, body []sourceLine, side role) ([]labeled, error) {
	var groups []labeled
	for pos, current := range body {
		trimmed := strings.TrimSpace(current.text)
		if trimmed == "" && !tableGap(body, pos) {
			continue
		}
		label, rest, found := cutLabel(strings.TrimPrefix(trimmed, "- "))
		if found && isKnownLabel(label) {
			group := labeled{label: label, line: current.line}
			if rest != "" {
				group.lines = append(group.lines, sourceLine{text: rest, line: current.line})
			}
			groups = append(groups, group)
			continue
		}
		if unknown, _, shaped := cutLabel(trimmed); shaped && side == roleLang {
			return nil, fmt.Errorf("%s:%d: unknown label %q", path, current.line, unknown)
		}
		if len(groups) == 0 {
			groups = append(groups, labeled{line: current.line})
		}
		last := &groups[len(groups)-1]
		text := trimmed
		if last.label == "" {
			text = strings.TrimRight(current.text, " \t")
		}
		last.lines = append(last.lines, sourceLine{text: text, line: current.line})
	}
	return groups, nil
}

func newConcept(path string, sec section, groups []labeled, side role) (Concept, error) {
	concept := Concept{ID: sec.title, Line: sec.line}
	for _, group := range groups {
		if err := concept.absorb(path, group, side); err != nil {
			return Concept{}, err
		}
	}
	return concept, concept.validate(path, side)
}

func (concept *Concept) absorb(path string, group labeled, side role) error {
	kinds := map[string]Kind{
		"Fact":     KindFact,
		"Override": KindOverride,
		"N/A":      KindNA,
		"See":      KindSee,
	}
	kind, isKind := kinds[group.label]
	where := fmt.Sprintf("%s:%d", path, group.line)
	switch {
	case group.label == "" && side == roleBase:
		concept.Text = append(concept.Text, group.lines...)
		return nil
	case group.label == "":
		return fmt.Errorf("%s: text without a label in %q", where, concept.ID)
	case len(group.lines) == 0:
		return fmt.Errorf("%s: label %q is empty", where, group.label)
	case side == roleBase && group.label != "Forbidden" && group.label != "Check":
		return fmt.Errorf("%s: label %q is not allowed in a base", where, group.label)
	case isKind && concept.Kind != KindBase:
		return fmt.Errorf(
			"%s: %q takes more than one of Fact, Override, N/A, See",
			where,
			concept.ID,
		)
	case isKind:
		concept.Kind, concept.Text = kind, group.lines
	case group.label == "Why":
		concept.Why = group.lines
	case group.label == "Forbidden":
		concept.Forbidden = append(concept.Forbidden, group.lines)
	default:
		concept.Check = append(concept.Check, group.lines)
	}
	return nil
}

func (concept *Concept) validate(path string, side role) error {
	switch {
	case side == roleBase && len(concept.Text) == 0:
		return fmt.Errorf("%s:%d: concept %q has no text", path, concept.Line, concept.ID)
	case concept.Kind == KindOverride && len(concept.Why) == 0:
		return fmt.Errorf("%s:%d: Override in %q needs a Why", path, concept.Line, concept.ID)
	case concept.Kind != KindOverride && len(concept.Why) > 0:
		return fmt.Errorf("%s:%d: Why without Override in %q", path, concept.Line, concept.ID)
	}
	return nil
}

func conceptsOf(path string, secs []section, side role) ([]Concept, error) {
	var concepts []Concept
	seen := map[string]bool{}
	for _, sec := range secs {
		if seen[sec.title] {
			return nil, fmt.Errorf("%s:%d: duplicate concept %q", path, sec.line, sec.title)
		}
		seen[sec.title] = true
		groups, err := parseLabeled(path, sec.body, side)
		if err != nil {
			return nil, err
		}
		concept, err := newConcept(path, sec, groups, side)
		if err != nil {
			return nil, err
		}
		concepts = append(concepts, concept)
	}
	return concepts, nil
}
