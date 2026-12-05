package family

import (
	"fmt"
	"strings"
)

type Resolved struct {
	ID   string
	Base Concept
	Lang Concept
}

func (resolved Resolved) isNumbered() bool {
	return resolved.Lang.Kind != KindNA && resolved.Lang.Kind != KindSee
}

func (concept Concept) Sentence() string {
	parts := make([]string, 0, len(concept.Text))
	for _, line := range concept.Text {
		parts = append(parts, line.text)
	}
	return strings.Join(parts, " ")
}

func (concept Concept) TextLine() int {
	if len(concept.Text) == 0 {
		return concept.Line
	}
	return concept.Text[0].line
}

func HasCodeSpan(text string) bool {
	_, rest, found := strings.Cut(text, "`")
	span, _, closed := strings.Cut(rest, "`")
	return found && closed && strings.TrimSpace(span) != ""
}

func resolve(base Base, lang Lang) ([]Resolved, error) {
	concepts := base.Clauses
	if lang.Variant != "" {
		var found bool
		concepts, found = base.Variant[lang.Variant]
		if !found {
			return nil, fmt.Errorf(
				"%s: variant %q is not in %s",
				lang.Path,
				lang.Variant,
				base.Path,
			)
		}
	}
	own := map[string]Concept{}
	for _, concept := range lang.Clauses {
		own[concept.ID] = concept
	}
	var out []Resolved
	for _, concept := range concepts {
		mine, ok := own[concept.ID]
		if !ok {
			return nil, fmt.Errorf(
				"%s: concept %q missing; add a ### %s section",
				lang.Path,
				concept.ID,
				concept.ID,
			)
		}
		delete(own, concept.ID)
		out = append(out, Resolved{ID: concept.ID, Base: concept, Lang: mine})
	}
	for _, concept := range lang.Clauses {
		if _, left := own[concept.ID]; left {
			return nil, fmt.Errorf("%s:%d: unknown concept %q", lang.Path, concept.Line, concept.ID)
		}
	}
	return out, nil
}
