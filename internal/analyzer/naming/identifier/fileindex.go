package identifier

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

type fileIndex struct {
	declared map[string]bool
	// checked lists, in source order, the names the rules judge; declared also holds
	// receivers and plain assignments, which only count as siblings.
	checked []syntax.Name
}

func newFileIndex(file *syntax.File) *fileIndex {
	idx := &fileIndex{declared: make(map[string]bool)}
	for _, name := range file.Names {
		if name.Sibling {
			idx.declared[name.Name] = true
		}
		if name.Judged {
			idx.checked = append(idx.checked, name)
		}
	}
	return idx
}

func (idx *fileIndex) counterSiblings(name, stem string) int {
	total := 0
	for other := range idx.declared {
		if otherStem, otherValue, ok := numberedStem(other); ok && other != name &&
			otherStem == stem && isCounterValue(otherValue) {
			total++
		}
	}
	return total
}

func (idx *fileIndex) hasNumberedSibling(name, stem string) bool {
	if idx.declared[stem] {
		return true
	}
	for other := range idx.declared {
		if other == name {
			continue
		}
		if otherStem, otherValue, ok := numberedStem(other); ok &&
			otherStem == stem && isCounterValue(otherValue) {
			return true
		}
	}
	return false
}

func isCounterValue(value int) bool {
	const maxCounterValue = 7
	// simplification: sequences over 7 report only the first 7. Upgrade path:
	// compare digit run length, require siblings to form a contiguous series.
	// Machine vocabulary (bit widths, hashes) starts at 8; a counter series can start at 0.
	return value >= 0 && value <= maxCounterValue
}
