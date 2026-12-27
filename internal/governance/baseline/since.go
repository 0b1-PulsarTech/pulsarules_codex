package baseline

import (
	"cmp"
	"maps"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type Side struct {
	Hits   []finding.Finding
	Source Source
	Units  Units
}

type Past struct {
	Side

	// The name a file has now, keyed by the name it had then.
	Renames map[string]string
}

type claim struct {
	hit    finding.Finding
	entry  Entry
	scope  scope
	isUsed bool
}

func Since(past Past, now Side) (fresh []finding.Finding) {
	claims := past.claims(now.Units)
	owners := now.owners(past, claims)
	for idx, hit := range now.Hits {
		switch {
		case owners[idx] < 0:
			fresh = append(fresh, added(hit))
		case hit.Size.Value > claims[owners[idx]].hit.Size.Value:
			fresh = append(fresh, grown(claims[owners[idx]].hit, hit))
		}
	}
	return fresh
}

func (now Side) owners(past Past, claims []claim) []int {
	names := make(map[string]string, len(past.Renames))
	for from, name := range past.Renames {
		names[name] = from
	}
	seen := make([]claim, len(now.Hits))
	owners := make([]int, len(now.Hits))
	for idx, hit := range now.Hits {
		then := cmp.Or(names[hit.File], hit.File)
		seen[idx] = claim{
			hit: hit, entry: Fingerprint(hit, now.Source),
			scope: scopeOf(hit, now.Units, then, past.Units),
		}
		owners[idx] = -1
	}
	// The unmoved lines claim first, so the one that is left names the line the branch added.
	for _, isSame := range []func(old, hit claim) bool{
		func(old, hit claim) bool { return old.scope.is(hit.scope) && old.isUnmoved(hit) },
		func(old, hit claim) bool { return old.scope.is(hit.scope) && old.isEdited(hit) },
		func(old, hit claim) bool { return old.scope.became(hit.scope) && old.isUnmoved(hit) },
		func(old, hit claim) bool { return old.scope.became(hit.scope) && old.isEdited(hit) },
	} {
		for idx, hit := range seen {
			if owners[idx] < 0 {
				owners[idx] = take(claims, func(old claim) bool { return isSame(old, hit) })
			}
		}
	}
	return owners
}

func isAlwaysNew(hit finding.Finding) bool { return hit.IsBuildError || hit.IsAboutChange }

func (old claim) isUnmoved(now claim) bool {
	if now.hit.Size.Of != "" {
		return old.measures(now.hit) && old.entry.Hash == now.entry.Hash
	}
	return !isAlwaysNew(now.hit) && old.entry == now.entry
}

func (old claim) isEdited(now claim) bool {
	hit := now.hit
	if hit.Size.Of != "" {
		return old.measures(hit)
	}
	// The raw message, since a swapped number on an edited line is another finding.
	return !isAlwaysNew(hit) && old.entry.Analyzer == hit.AnalyzerID &&
		old.entry.File == hit.File && old.hit.Message == hit.Message
}

func (past Past) claims(now Units) []claim {
	claims := make([]claim, len(past.Hits))
	for idx, hit := range past.Hits {
		entry := Fingerprint(hit, past.Source)
		if name, isRenamed := past.Renames[hit.File]; isRenamed {
			entry.File = name
		}
		hit.Size.In = past.dirNow(hit.Size)
		claims[idx] = claim{
			hit: hit, entry: entry, scope: scopeOf(hit, past.Units, entry.File, now),
		}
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
