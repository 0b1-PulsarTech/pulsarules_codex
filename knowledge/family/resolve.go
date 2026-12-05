package family

import "fmt"

type Resolved struct {
	ID   string
	Base Concept
	Lang Concept
}

func (resolved Resolved) isNumbered() bool {
	return resolved.Lang.Kind != KindNA && resolved.Lang.Kind != KindSee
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
