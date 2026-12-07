package fieldshape

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func (analyzer *Analyzer) ruleA(
	item unit, minGroup int, groups []group, folded map[string]bool,
) []finding.Finding {
	var hits []finding.Finding
	for _, found := range groups {
		if len(found.members) < minGroup || len(found.members) >= len(item.entries) ||
			found.allBool() || folded[found.prefix] {
			continue
		}
		names := make([]string, 0, len(found.members))
		for _, member := range found.members {
			names = append(names, member.name)
		}
		hits = append(hits, analyzer.reporter.At(
			item.Path, item.Line,
			strings.Join(names, ", ")+" share the prefix "+found.display(),
			"move them into one struct (e.g. "+found.shape()+
				") and keep a single field of that type",
		))
	}
	return hits
}

func (items group) sharedWords() int {
	first := items.members[0].words
	count := len(first) - 1
	for _, member := range items.members[1:] {
		count = min(count, len(member.words)-1)
		for idx := 0; idx < count; idx++ {
			if !strings.EqualFold(member.words[idx], first[idx]) {
				count = idx
				break
			}
		}
	}
	return max(count, 1)
}

func (items group) display() string {
	return strings.Join(items.members[0].words[:items.sharedWords()], "")
}

func (items group) remainders() []string {
	skip := items.sharedWords()
	out := make([]string, 0, len(items.members))
	for _, member := range items.members {
		out = append(out, titled(member.words[skip:]))
	}
	return out
}

func (items group) shape() string {
	return items.display() + "{" + strings.Join(items.remainders(), ", ") + "}"
}

func titled(words []string) string {
	var out strings.Builder
	for _, word := range words {
		first, size := utf8.DecodeRuneInString(word)
		out.WriteRune(unicode.ToUpper(first))
		out.WriteString(word[size:])
	}
	return out.String()
}

func joinAnd(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
