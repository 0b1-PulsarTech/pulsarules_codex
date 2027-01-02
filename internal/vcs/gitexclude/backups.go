package gitexclude

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

// A glob cannot say "digits only", so a second line gives back any name with more after the number.
const (
	numberedTail = ".[0-9]*"
	notNumber    = "[!0-9]*"
)

func copyLines(rel string) []string {
	first := pattern(rel + ownedfile.BackupSuffix)
	return []string{first, first + numberedTail, "!" + first + numberedTail + notNumber}
}

func copiedLine(line string) (base string, isCopy bool) {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "!"), notNumber)
	return strings.CutSuffix(strings.TrimSuffix(line, numberedTail), ownedfile.BackupSuffix)
}

func (repo repoPaths) withoutVersionedCopies(entries []string) []string {
	return slices.DeleteFunc(slices.Clone(entries), func(line string) bool {
		base, isCopy := copiedLine(line)
		return isCopy && repo.isVersioned(strings.TrimPrefix(literal(base), "/"))
	})
}

func (repo repoPaths) isVersioned(rel string) bool {
	tracked, err := repo.git.IsTracked(rel)
	// An unanswered question counts as versioned: a copy left visible is the smaller harm.
	return err != nil || tracked
}

func withoutStrayCopies(entries []string) []string {
	return slices.DeleteFunc(slices.Clone(entries), func(line string) bool {
		base, isCopy := copiedLine(line)
		return isCopy && !slices.Contains(entries, base)
	})
}
