package vcs

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

var errNotASpan = errors.New("vcs: want a two-sided range A..B")

func (repo *Repository) RangeChanges(rng string) ([]Change, error) {
	if strings.TrimSpace(rng) == "" {
		return nil, errBlankRange
	}
	// A lone revision would make git diff compare it with the worktree.
	if !strings.Contains(rng, "..") {
		return nil, errNotASpan
	}
	// Deletions are filtered out: no file is left to analyze.
	out, err := runGitWithin(
		diffTimeout, repo.root, "diff", "--name-only", "-z", "--find-renames",
		"--diff-filter=d", "--no-color", "--no-ext-diff", "--no-textconv",
		"--end-of-options", rng,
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

func (repo *Repository) Entry(side Side, file string) (mode, id string, err error) {
	args := []string{"--literal-pathspecs", "ls-tree", "-z", "HEAD", "--", file}
	idField := 2
	if side == Staged {
		args = []string{"--literal-pathspecs", "ls-files", "-s", "-z", "--", file}
		idField = 1
	}
	var out string
	out, err = runGit(repo.root, args...)
	if err != nil {
		return "", "", fmt.Errorf("read %s entry %s: %w", side, file, err)
	}
	mode, id, err = parseEntry(out, file, idField)
	if err != nil {
		return "", "", fmt.Errorf("read %s entry %s: %w", side, file, err)
	}
	return mode, id, nil
}

func (repo *Repository) Dir(side Side, dir string) ([]string, error) {
	entries, err := repo.list(side, dir)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(
		entries,
		func(entry string) bool { return path.Dir(entry) != dir },
	), nil
}

func (repo *Repository) Files(side Side, dir string) ([]string, error) {
	return repo.list(side, dir, "-r")
}

func (repo *Repository) list(side Side, dir string, headFlags ...string) ([]string, error) {
	args := append([]string{"--literal-pathspecs", "ls-tree", "-z", "--name-only"}, headFlags...)
	args = append(args, "HEAD")
	if side == Staged {
		args = []string{"--literal-pathspecs", "ls-files", "-z", "--cached"}
	}
	if dir != "." {
		args = append(args, "--", dir+"/")
	}
	out, err := runGit(repo.root, args...)
	if err != nil {
		return nil, fmt.Errorf("list %s dir %s: %w", side, dir, err)
	}
	return slices.DeleteFunc(strings.Split(out, "\x00"), func(entry string) bool {
		return entry == ""
	}), nil
}

func parseEntry(out, want string, idField int) (mode, id string, err error) {
	entries := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	if len(entries) != 1 || entries[0] == "" {
		return "", "", fmt.Errorf("want exactly one entry, got %d", len(entries))
	}
	// ls-tree prints "mode type id" and ls-files -s "mode id stage", so the id field differs.
	meta, got, ok := strings.Cut(entries[0], "\t")
	fields := strings.Fields(meta)
	if !ok || got != want || len(fields) <= idField {
		return "", "", fmt.Errorf("unexpected entry %q", entries[0])
	}
	return fields[0], fields[idField], nil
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
	args := append([]string{
		"log", "--reverse", "--raw", "-t", "-z", "--no-abbrev", "--no-renames", "--root",
		"--diff-merges=first-parent", "--diff-filter=AMT", "--no-color", "--no-ext-diff",
		"--no-textconv", "--no-show-signature", "--format=%x01%H",
	}, revs...)
	out, err := runGitWithin(rangeTimeout, repo.root, args...)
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
	meta, isMeta := strings.CutPrefix(field, ":")
	const (
		newModeAt = 1
		newIDAt   = 3
		treeMode  = "040000"
	)
	parts := strings.Fields(meta)
	if !isMeta || len(parts) <= newIDAt {
		return "", false
	}
	// Trees are listed only for their names: a directory's files are read on their own,
	// so only an empty tree (which has no file to carry the name) is kept.
	isEmptyTree := parts[newIDAt] == emptyTreeSHA1 || parts[newIDAt] == emptyTreeSHA256
	return parts[newIDAt], parts[newModeAt] == treeMode && !isEmptyTree
}
