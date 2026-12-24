package vcs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

var errNotASpan = errors.New("vcs: want a two-sided range A..B")

type revSet struct {
	name string
	revs []string
}

func (repo *Repository) ReadingRange(name string, revs ...string) *Repository {
	// For a set of commits no A..B says: the range called name is read as these rev-list args.
	reading := *repo
	reading.set = revSet{name: name, revs: revs}
	return &reading
}

func (repo *Repository) setFor(rng string) ([]string, bool) {
	return repo.set.revs, repo.set.name != "" && repo.set.name == rng
}

func (repo *Repository) RangeChanges(rng string) ([]Change, error) {
	if strings.TrimSpace(rng) == "" {
		return nil, errBlankRange
	}
	if revs, isSet := repo.setFor(rng); isSet {
		return repo.touched(revs)
	}
	// A lone revision would make git diff compare it with the worktree.
	if !strings.Contains(rng, "..") {
		return nil, errNotASpan
	}
	// Deletions are filtered out: no file is left to analyze.
	out, err := repo.gitWithin(diffTimeout, "diff", "--name-only", "-z", "--diff-filter=d",
		"--no-color", "--no-ext-diff", "--no-textconv", "--end-of-options", rng,
	)
	if err != nil {
		return nil, fmt.Errorf("read files changed in %q: %s", rng, gitReason(err))
	}
	var changes []Change
	for file := range strings.SplitSeq(out, "\x00") {
		if file != "" {
			changes = append(changes, Change{Path: file, Extension: language.Extension(file)})
		}
	}
	return changes, nil
}

func (repo *Repository) touched(revs []string) ([]Change, error) {
	// A combined merge diff names only what differs from every parent, not what a side brought.
	args := append([]string{
		"log", "--name-only", "-z", "--format=", "--root", "--no-renames", "--diff-filter=d",
		"--diff-merges=combined", "--no-color", "--no-ext-diff", "--no-textconv",
		"--no-show-signature",
	}, revs...)
	out, err := repo.gitWithin(diffTimeout, args...)
	if err != nil {
		return nil, fmt.Errorf("read files of the listed commits: %s", gitReason(err))
	}
	files := strings.Split(out, "\x00")
	slices.Sort(files)
	var changes []Change
	for _, file := range slices.Compact(files) {
		// A later commit of the set may delete what an earlier one touched.
		if _, statErr := os.Lstat(filepath.Join(repo.root, file)); file == "" || statErr != nil {
			continue
		}
		changes = append(changes, Change{Path: file, Extension: language.Extension(file)})
	}
	return changes, nil
}

const (
	emptyTreeSHA1   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	emptyTreeSHA256 = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"
)

type AddedBlob struct {
	Commit string
	Path   string
	OID    string
}

func (repo *Repository) AddedBlobs(rng string) ([]AddedBlob, error) {
	const rangeTimeout = 60 * time.Second
	if strings.TrimSpace(rng) == "" {
		return nil, errBlankRange
	}
	revs, _ := repo.revArgs(rng)
	// A merge diffs against its first parent only, so a file added in the merge itself is listed
	// while the side commits are still walked on their own.
	merges := "--diff-merges=first-parent"
	if _, isSet := repo.setFor(rng); isSet {
		// A listed set leaves out published sides, which a first parent diff would bring back.
		merges = "--diff-merges=combined"
	}
	args := append([]string{
		"log", "--reverse", "--raw", "-t", "-z", "--no-abbrev", "--no-renames", "--root",
		merges, "--diff-filter=AMT", "--no-color", "--no-ext-diff",
		"--no-textconv", "--no-show-signature", "--format=%x01%H",
	}, revs...)
	out, err := repo.gitWithin(rangeTimeout, args...)
	if err != nil {
		return nil, fmt.Errorf("read added blobs in %q: %s", rng, gitReason(err))
	}
	return parseAdded(strings.Split(out, "\x00")), nil
}

func parseAdded(fields []string) []AddedBlob {
	var (
		added  []AddedBlob
		commit string
		oid    string
		drop   bool
	)
	for _, field := range fields {
		if oid != "" {
			// A path field follows its meta field; an all-zero id marks a deletion.
			if !drop && strings.Trim(oid, "0") != "" {
				added = append(added, AddedBlob{Commit: commit, Path: field, OID: oid})
			}
			oid = ""
			continue
		}
		field = strings.TrimPrefix(field, "\n")
		if head, isHeader := strings.CutPrefix(field, "\x01"); isHeader {
			commit = head
			continue
		}
		oid, drop = metaOID(field)
	}
	return added
}

func metaOID(field string) (oid string, drop bool) {
	const treeMode = "040000"
	meta := strings.TrimLeft(field, ":")
	// A combined diff carries a colon, a mode and an id per parent before the result's own.
	parents := len(field) - len(meta)
	parts := strings.Fields(meta)
	newModeAt, newIDAt := parents, 2*parents+1
	if parents == 0 || len(parts) <= newIDAt {
		return "", false
	}
	// Trees are listed only for their names: a directory's files are read on their own,
	// so only an empty tree (which has no file to carry the name) is kept.
	isEmptyTree := parts[newIDAt] == emptyTreeSHA1 || parts[newIDAt] == emptyTreeSHA256
	return parts[newIDAt], parts[newModeAt] == treeMode && !isEmptyTree
}
