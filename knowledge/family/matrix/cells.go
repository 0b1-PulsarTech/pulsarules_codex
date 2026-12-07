package matrix

import "github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"

const (
	goLang     = "go"
	goOnlyCell = "Go-only"
)

func matrixLangs() []string { return []string{goLang, "typescript", "python", "dart"} }

type conceptRef struct {
	id      string
	group   string
	variant string
}

func conceptRefs(fam family.Family) []conceptRef {
	var refs []conceptRef
	for _, concept := range fam.Base.Clauses {
		refs = append(refs, conceptRef{id: concept.ID})
	}
	for _, group := range fam.Base.Groups {
		for _, concept := range fam.Base.Group[group] {
			refs = append(refs, conceptRef{id: concept.ID, group: group})
		}
	}
	for _, variant := range fam.Base.Variants {
		for _, concept := range fam.Base.Variant[variant] {
			refs = append(refs, conceptRef{id: concept.ID, variant: variant})
		}
	}
	return refs
}

func isGoOnly(kinds map[string]family.Kind) bool {
	goKind, ok := kinds[goLang]
	if !ok || goKind == family.KindNA || goKind == family.KindSee || len(kinds) < 2 {
		return false
	}
	for lang, kind := range kinds {
		if lang != goLang && kind != family.KindNA {
			return false
		}
	}
	return true
}

func kindLabel(kind family.Kind) string {
	labels := map[family.Kind]string{
		family.KindBase:     "slot",
		family.KindFact:     "Fact",
		family.KindOverride: "Override",
		family.KindNA:       "N/A",
		family.KindSee:      "See",
	}
	return labels[kind]
}

func kindOf(fam family.Family, lang string, ref conceptRef) (family.Kind, bool) {
	for _, member := range fam.Members {
		if member.Lang != lang || member.Variant != ref.variant {
			continue
		}
		if member.Group != "" && ref.group != "" && member.Group != ref.group {
			continue
		}
		for _, item := range member.Resolved {
			if item.ID == ref.id {
				return item.Lang.Kind, true
			}
		}
	}
	if ref.variant == "" {
		return family.KindBase, false
	}
	for _, member := range fam.Members {
		if member.Lang == lang && member.Variant == "" {
			concept, declared := member.Doc.Variants[ref.variant]
			return concept.Kind, declared
		}
	}
	return family.KindBase, false
}
