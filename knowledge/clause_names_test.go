package knowledge

import (
	"slices"
	"strings"
	"testing"
)

func TestFamilyClauseIDs_AreNamed(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	danglers := []string{
		"a", "an", "the", "of", "to", "in", "on", "for", "by", "or", "and", "you", "your",
		"it", "its", "is", "are", "be", "with", "that", "this", "when", "before", "after",
		"at", "as",
	}
	for _, fam := range idx.Families {
		for _, concept := range fam.Base.Clauses {
			words := strings.Split(concept.ID, "-")
			if slices.ContainsFunc(
				words,
				func(word string) bool { return len(word) < 2 && word != "a" },
			) {
				t.Errorf("%s: clause id %q has a one-letter word", fam.Name, concept.ID)
			}
			if slices.Contains(danglers, words[len(words)-1]) {
				t.Errorf(
					"%s: clause id %q ends on a dangling %q",
					fam.Name,
					concept.ID,
					words[len(words)-1],
				)
			}
		}
	}
}
