package trust

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type (
	Digest   string
	Identity string
)

func DigestOf(root string, entries []projectfile.DelegatedEntry) Digest {
	sorted := slices.Clone(entries)
	// Ids are unique per file, so sorting makes the digest blind to order alone.
	slices.SortFunc(sorted, func(left, right projectfile.DelegatedEntry) int {
		return strings.Compare(left.ID, right.ID)
	})
	var encoded []byte
	for _, entry := range sorted {
		// Quoted fields keep a boundary between values, so no two command sets encode alike.
		fields := append([]string{entry.ID, entry.Dir, entry.Format, entry.Rule}, entry.Run...)
		encoded = strconv.AppendInt(encoded, int64(len(fields)), 10)
		for _, field := range fields {
			encoded = strconv.AppendQuote(encoded, field)
		}
		// The count above fixes where the run ends, so one sum per argument follows unambiguously.
		for _, sum := range argDigests(root, entry.Dir, entry.Run) {
			encoded = strconv.AppendQuote(encoded, sum)
		}
		encoded = append(encoded, '\n')
	}
	sum := sha256.Sum256(encoded)
	return Digest(hex.EncodeToString(sum[:]))
}

func Identify(root string) Identity {
	dir := root
	// Linked worktrees share one common dir, so one grant covers every checkout of the repo.
	if gitDir, err := vcs.CommonDir(root); err == nil {
		dir = gitDir
	}
	return Identity(physical(dir))
}

func physical(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return filepath.Clean(dir)
	}
	if resolved, evalErr := filepath.EvalSymlinks(abs); evalErr == nil {
		return resolved
	}
	return abs
}
