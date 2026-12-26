package baseline

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"

type Past struct {
	Hits   []finding.Finding
	Source Source
	// The name a file has now, keyed by the name it had then.
	Renames map[string]string
}

type claim struct {
	hit    finding.Finding
	entry  Entry
	isUsed bool
}

func Since(past Past, hits []finding.Finding, src Source) (fresh []finding.Finding) {
	claims := past.claims()
	entries := make([]Entry, len(hits))
	isKnown := make([]bool, len(hits))
	// The unmoved lines claim first, so the one that is left names the line the branch added.
	for idx, hit := range hits {
		entries[idx] = Fingerprint(hit, src)
		isKnown[idx] = !hit.IsBuildError && take(claims, func(old claim) bool {
			return old.entry == entries[idx]
		})
	}
	for idx, hit := range hits {
		if isKnown[idx] {
			continue
		}
		// The raw message, since a swapped number on an edited line is another finding.
		isEdited := !hit.IsBuildError && take(claims, func(old claim) bool {
			return old.entry.Analyzer == hit.AnalyzerID && old.entry.File == hit.File &&
				old.hit.Message == hit.Message
		})
		if !isEdited {
			fresh = append(fresh, hit)
		}
	}
	return fresh
}

func (past Past) claims() []claim {
	claims := make([]claim, len(past.Hits))
	for idx, hit := range past.Hits {
		entry := Fingerprint(hit, past.Source)
		if name, isRenamed := past.Renames[hit.File]; isRenamed {
			entry.File = name
		}
		claims[idx] = claim{hit: hit, entry: entry}
	}
	return claims
}

func take(claims []claim, matches func(claim) bool) bool {
	for idx := range claims {
		if !claims[idx].isUsed && matches(claims[idx]) {
			claims[idx].isUsed = true
			return true
		}
	}
	return false
}
