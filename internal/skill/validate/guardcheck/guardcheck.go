package guardcheck

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const kindChecked = "checked"

type Entry struct {
	Kind string
	Hash string
	Head string
}

type Manifest map[string][]Entry

func Extract(text string) []Entry {
	var entries []Entry
	for _, block := range fencedBlocks(text) {
		body := normalise(block)
		entries = append(entries, entryOf("block", body, firstLine(body)))
	}
	for line := range strings.SplitSeq(text, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "Checked by:") {
			entries = append(entries, entryOf(kindChecked, trimmed, trimmed))
		}
	}
	return slices.SortedFunc(slices.Values(entries), compareEntries)
}

func entryOf(kind, content, head string) Entry {
	const hashBytes = 8

	sum := sha256.Sum256([]byte(content))
	return Entry{Kind: kind, Hash: hex.EncodeToString(sum[:hashBytes]), Head: printable(head)}
}

func compareEntries(left, right Entry) int {
	return strings.Compare(left.Kind+left.Hash, right.Kind+right.Hash)
}

func normalise(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for index, line := range lines {
		lines[index] = strings.TrimRight(line, " \t\r")
	}
	return strings.Join(lines, "\n")
}

func firstLine(text string) string {
	first, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(first)
}

func printable(text string) string {
	text = strings.Map(func(char rune) rune {
		if char < ' ' || char > '~' {
			return '?'
		}
		return char
	}, text)
	const maxHead = 80

	return text[:min(len(text), maxHead)]
}

func Lost(saved, current Manifest) []string {
	var problems []string
	for _, owner := range slices.Sorted(maps.Keys(saved)) {
		have := map[string]int{}
		for _, entry := range current[owner] {
			have[entry.Kind+entry.Hash]++
		}
		for _, entry := range saved[owner] {
			key := entry.Kind + entry.Hash
			if have[key] > 0 {
				have[key]--
				continue
			}
			problems = append(problems, lostMessage(owner, entry))
		}
	}
	return problems
}

func lostMessage(owner string, entry Entry) string {
	if entry.Kind == kindChecked {
		return fmt.Sprintf("%s lost %q", owner, entry.Head)
	}
	return fmt.Sprintf("%s lost example block starting %q", owner, entry.Head)
}

func Format(manifest Manifest) string {
	var out strings.Builder
	for _, owner := range slices.Sorted(maps.Keys(manifest)) {
		for _, entry := range manifest[owner] {
			fmt.Fprintf(&out, "%s\t%s\t%s\t%s\n", owner, entry.Kind, entry.Hash, entry.Head)
		}
	}
	return out.String()
}

func Parse(text string) (Manifest, error) {
	manifest := Manifest{}
	for number, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if line == "" {
			continue
		}
		owner, rest, hasKind := strings.Cut(line, "\t")
		kind, rest, hasHash := strings.Cut(rest, "\t")
		hash, head, hasHead := strings.Cut(rest, "\t")
		if !hasKind || !hasHash || !hasHead {
			return nil, fmt.Errorf("manifest line %d is not 4 tab-separated fields", number+1)
		}
		manifest[owner] = append(manifest[owner], Entry{Kind: kind, Hash: hash, Head: head})
	}
	return manifest, nil
}
