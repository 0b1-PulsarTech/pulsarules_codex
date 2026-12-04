package skillrank

import (
	"math"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type phrase struct {
	text   string
	kind   Kind
	weight float64
	stems  []string
	mass   float64
}

type entry struct {
	id         string
	order      int
	languages  []string
	extensions []string
	phrases    []phrase
	vocabulary []string
}

type Catalog struct {
	index   *knowledge.Index
	entries []entry
	idf     map[string]float64
}

func newCatalog(index *knowledge.Index) *Catalog {
	catalog := &Catalog{index: index, idf: map[string]float64{}}
	if index == nil {
		return catalog
	}
	excluded := excludedSkills(index)
	rows := dispatchPhrases(index)
	for _, skill := range index.SkillsOrdered() {
		if excluded[skill.ID] {
			continue
		}
		catalog.entries = append(catalog.entries, buildEntry(skill, rows[skill.ID]))
	}
	catalog.weigh()
	return catalog
}

func excludedSkills(index *knowledge.Index) map[string]bool {
	excluded := map[string]bool{"project-router": true}
	baseline := index.Router.Baseline
	for _, group := range [][]knowledge.RouterBaselineEntry{baseline.Always, baseline.CommitLast} {
		for _, item := range group {
			excluded[item.Skill] = true
		}
	}
	for _, skill := range index.Skills {
		if skill.AlwaysLoad {
			excluded[skill.ID] = true
		}
	}
	return excluded
}

func dispatchPhrases(index *knowledge.Index) map[string][]phrase {
	const (
		primaryWeight   = 3.0
		secondaryWeight = 1.5
	)
	rows := map[string][]phrase{}
	for _, row := range index.Router.Dispatch {
		for position, id := range row.Skills {
			weight := primaryWeight
			if position > 0 {
				weight = secondaryWeight
			}
			rows[id] = append(rows[id], newPhrase(row.Signal, KindDispatch, weight))
		}
	}
	return rows
}

func newPhrase(text string, kind Kind, weight float64) phrase {
	return phrase{text: text, kind: kind, weight: weight, stems: dedupeStems(tokenize(text))}
}

func dedupeStems(stems []string) []string {
	slices.Sort(stems)
	return slices.Compact(stems)
}

func buildEntry(skill knowledge.Skill, dispatch []phrase) entry {
	const triggerWeight = 3.0
	ent := entry{id: skill.ID, order: skill.Order, languages: skill.Languages}
	for _, trigger := range skill.Triggers {
		ent.phrases = append(ent.phrases, newPhrase(trigger, KindTrigger, triggerWeight))
	}
	ent.phrases = append(ent.phrases, dispatch...)
	words := tokenize(skill.Description)
	for _, item := range ent.phrases {
		words = append(words, item.stems...)
	}
	ent.vocabulary = dedupeStems(words)
	for _, item := range ent.phrases {
		for field := range strings.FieldsSeq(item.text) {
			if ext, ok := extensionOf(field); ok && !slices.Contains(ent.extensions, ext) {
				ent.extensions = append(ent.extensions, ext)
			}
		}
	}
	return ent
}

func (catalog *Catalog) weigh() {
	documents := map[string]int{}
	for _, ent := range catalog.entries {
		seen := map[string]bool{}
		for _, item := range ent.phrases {
			for _, word := range item.stems {
				seen[word] = true
			}
		}
		for _, word := range ent.vocabulary {
			seen[word] = true
		}
		for word := range seen {
			documents[word]++
		}
	}
	for word, count := range documents {
		catalog.idf[word] = math.Log(1 + float64(len(catalog.entries))/float64(count))
	}
	for entryIdx := range catalog.entries {
		for phraseIdx := range catalog.entries[entryIdx].phrases {
			item := &catalog.entries[entryIdx].phrases[phraseIdx]
			item.mass = catalog.massOf(item.stems)
		}
	}
}

func (catalog *Catalog) massOf(stems []string) float64 {
	var mass float64
	for _, word := range stems {
		mass += catalog.idf[word]
	}
	return mass
}

func extensionOf(field string) (string, bool) {
	trimmed := strings.Trim(strings.ToLower(field), "()[],;:/'\"`")
	if len(trimmed) < 2 || !strings.ContainsAny(trimmed[1:], "abcdefghijklmnopqrstuvwxyz") {
		return "", false
	}
	isExtension := strings.HasPrefix(trimmed, ".") || strings.HasPrefix(trimmed, "_test.")
	if !isExtension || strings.HasSuffix(trimmed, ".") {
		return "", false
	}
	return trimmed, true
}
