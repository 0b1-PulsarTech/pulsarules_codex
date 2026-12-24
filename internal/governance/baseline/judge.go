package baseline

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"

type Verdict struct {
	New   []finding.Finding
	Added []Entry
	Kept  []Entry
	Stale []Entry
}

func Judge(base []Entry, hits []finding.Finding, src Source) Verdict {
	remaining := make(map[Entry]int, len(base))
	for _, entry := range base {
		remaining[entry]++
	}
	var verdict Verdict
	for _, hit := range hits {
		entry := Fingerprint(hit, src)
		if remaining[entry] > 0 && !hit.IsBuildError {
			remaining[entry]--
			verdict.Kept = append(verdict.Kept, entry)
			continue
		}
		verdict.New = append(verdict.New, hit)
		verdict.Added = append(verdict.Added, entry)
	}
	for _, entry := range base {
		if remaining[entry] > 0 {
			remaining[entry]--
			verdict.Stale = append(verdict.Stale, entry)
		}
	}
	return verdict
}
