package skillrank

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Ranker struct {
	catalog *Catalog
}

func New(index *knowledge.Index) *Ranker {
	return &Ranker{catalog: newCatalog(index)}
}

func (ranker *Ranker) Rank(signals Signals, options Options) []Pick {
	const (
		defaultLimit = 3
		defaultFloor = 2.0
	)
	sources := buildSources(signals)
	files := newFileSet(signals.Files)
	floor := cmp.Or(options.Floor, defaultFloor)
	picks := []Pick{}
	for _, ent := range ranker.catalog.entries {
		if !ranker.eligible(ent, options) {
			continue
		}
		if pick := ranker.score(ent, sources, files); pick.Score >= floor {
			picks = append(picks, pick)
		}
	}
	slices.SortStableFunc(picks, func(left, right Pick) int {
		return cmp.Compare(right.Score, left.Score)
	})
	picks = keepNearTop(picks)
	return picks[:min(len(picks), cmp.Or(options.Limit, defaultLimit))]
}

func keepNearTop(picks []Pick) []Pick {
	const nearTop = 0.6
	if len(picks) == 0 {
		return picks
	}
	cut := picks[0].Score * nearTop
	return slices.DeleteFunc(picks, func(pick Pick) bool { return pick.Score < cut })
}

func (ranker *Ranker) eligible(ent entry, options Options) bool {
	if options.Installed != nil && !options.Installed(ent.id) {
		return false
	}
	return len(options.Languages) == 0 || ranker.catalog.index.Fits(ent.id, options.Languages...)
}

func (ranker *Ranker) score(ent entry, sources []textSource, files fileSet) Pick {
	pick := Pick{Skill: ent.id}
	for _, src := range sources {
		pick.Evidence = appendIf(pick.Evidence, ranker.bestPhrase(ent, src))
		pick.Evidence = appendIf(pick.Evidence, ranker.vocabularyMatch(ent, src))
	}
	pick.Evidence = appendIf(pick.Evidence, files.evidence(ent))
	for _, item := range pick.Evidence {
		pick.Score += item.Score
	}
	return pick
}

func appendIf(list []Evidence, item Evidence) []Evidence {
	if item.Score <= 0 {
		return list
	}
	return append(list, item)
}

func (ranker *Ranker) bestPhrase(ent entry, src textSource) Evidence {
	var best Evidence
	for _, item := range ent.phrases {
		matched := ranker.matchedMass(item.stems, src)
		if matched == 0 {
			continue
		}
		if score := item.weight * src.weight * matched / item.mass; score > best.Score {
			best = Evidence{Kind: item.kind, Source: src.origin, Detail: item.text, Score: score}
		}
	}
	return best
}

func (ranker *Ranker) vocabularyMatch(ent entry, src textSource) Evidence {
	const (
		vocabularyWeight = 2.5
		vocabularyScale  = 6.0
	)
	matched := ranker.matchedMass(ent.vocabulary, src)
	score := vocabularyWeight * src.weight * min(1, matched/vocabularyScale)
	return Evidence{Kind: KindVocabulary, Source: src.origin, Score: score}
}

func (ranker *Ranker) matchedMass(stems []string, src textSource) float64 {
	var mass float64
	for _, word := range stems {
		if _, found := src.stems[word]; found {
			mass += ranker.catalog.idf[word]
		}
	}
	return mass
}
