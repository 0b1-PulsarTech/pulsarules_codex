package skillcheck

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Digests(idx *knowledge.Index) []string {
	var problems []string
	for _, lang := range digest.Languages(idx) {
		sections, err := digest.Render(idx, digest.Request{Languages: []string{lang}})
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		for _, section := range sections {
			if size := len(section.Text); size > digest.MaxBytes {
				problems = append(problems, fmt.Sprintf(
					"digest for %s is %d bytes, over the %d-byte ceiling", lang, size,
					digest.MaxBytes,
				))
			}
		}
	}
	// A skill with no languages sits in every language's digest, so its error repeats.
	slices.Sort(problems)
	return slices.Compact(problems)
}
