package baseline

import (
	"maps"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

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
	owners := make([]int, len(hits))
	// The unmoved lines claim first, so the one that is left names the line the branch added.
	for idx, hit := range hits {
		entry := Fingerprint(hit, src)
		owners[idx] = take(claims, func(old claim) bool { return old.isUnmoved(hit, entry) })
	}
	for idx, hit := range hits {
		if owners[idx] < 0 {
			owners[idx] = take(claims, func(old claim) bool { return old.isEdited(hit) })
		}
		switch {
		case owners[idx] < 0:
			fresh = append(fresh, added(hit))
		case hit.Size.Value > claims[owners[idx]].hit.Size.Value:
			fresh = append(fresh, grown(claims[owners[idx]].hit, hit))
		}
	}
	return fresh
}

func isAlwaysNew(hit finding.Finding) bool { return hit.IsBuildError || hit.IsAboutChange }

func (old claim) isUnmoved(hit finding.Finding, entry Entry) bool {
	if hit.Size.Of != "" {
		return old.measures(hit) && old.entry.Hash == entry.Hash
	}
	return !isAlwaysNew(hit) && old.entry == entry
}

func (old claim) isEdited(hit finding.Finding) bool {
	if hit.Size.Of != "" {
		return old.measures(hit)
	}
	// The raw message, since a swapped number on an edited line is another finding.
	return !isAlwaysNew(hit) && old.entry.Analyzer == hit.AnalyzerID &&
		old.entry.File == hit.File && old.hit.Message == hit.Message
}

func (past Past) claims() []claim {
	claims := make([]claim, len(past.Hits))
	for idx, hit := range past.Hits {
		entry := Fingerprint(hit, past.Source)
		if name, isRenamed := past.Renames[hit.File]; isRenamed {
			entry.File = name
		}
		hit.Size.In = past.dirNow(hit.Size)
		claims[idx] = claim{hit: hit, entry: entry}
	}
	return claims
}

func (past Past) dirNow(size finding.Size) string {
	if size.In == "" {
		return ""
	}
	moved := map[string]int{}
	for _, from := range slices.Sorted(maps.Keys(past.Renames)) {
		if path.Dir(from) != size.In || !isCounted(from) {
			continue
		}
		dir := path.Dir(past.Renames[from])
		moved[dir]++
		// Most of its files went there, so it is the same directory under another name.
		if dir != size.In && moved[dir]*2 > size.Value {
			return dir
		}
	}
	return size.In
}

func isCounted(file string) bool {
	// The files whose number is the size of a directory.
	extensions := language.Extensions(
		language.Go, language.Dart, language.Python,
		language.TypeScript, language.JavaScript, language.Svelte,
	)
	return slices.Contains(extensions, path.Ext(file)) && !testfile.Defaults().IsTest(file)
}

func take(claims []claim, matches func(claim) bool) int {
	idx := slices.IndexFunc(claims, func(old claim) bool { return !old.isUsed && matches(old) })
	if idx >= 0 {
		claims[idx].isUsed = true
	}
	return idx
}
