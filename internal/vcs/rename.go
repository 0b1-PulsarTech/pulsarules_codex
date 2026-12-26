package vcs

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type Rename struct {
	OldPath string
	NewPath string
	Score   int
}

func (repo *Repository) StagedRenames(minScore int) ([]Rename, error) {
	// -z keeps non-ASCII paths unquoted; the --no-* flags keep user diff config out of the parse.
	out, err := repo.git("diff", "--cached", "--name-status", "-z",
		"--no-color", "--no-ext-diff", "--no-textconv",
		fmt.Sprintf("--find-renames=%d%%", minScore),
	)
	if err != nil {
		return nil, fmt.Errorf("read staged renames: %w", err)
	}
	return parseNameStatus(strings.Split(out, "\x00")), nil
}

func (repo *Repository) RenamesSince(base string) ([]Rename, error) {
	out, err := repo.gitWithin(diffTimeout, "--no-optional-locks", "diff", "--name-status", "-z",
		"--no-color", "--no-ext-diff", "--no-textconv", "--find-renames", base, "--")
	if err != nil {
		return nil, fmt.Errorf("read renames since base: %w", err)
	}
	return parseNameStatus(strings.Split(out, "\x00")), nil
}

func parseNameStatus(fields []string) []Rename {
	const (
		nameStatusSingleWidth = 2
		nameStatusPairWidth   = 3
	)
	var renames []Rename
	// A rename or copy line is status, old, new; any other is status, path.
	for pos := 0; pos < len(fields); {
		status := fields[pos]
		if status == "" {
			pos++
			continue
		}
		isPair := strings.HasPrefix(status, "R") || strings.HasPrefix(status, "C")
		width := nameStatusSingleWidth
		if isPair {
			width = nameStatusPairWidth
		}
		if pos+width > len(fields) {
			break
		}
		if score, err := strconv.Atoi(status[1:]); err == nil && strings.HasPrefix(status, "R") {
			renames = append(renames, Rename{
				OldPath: fields[pos+1], NewPath: fields[pos+2], Score: score,
			})
		}
		pos += width
	}
	return renames
}

type NumstatEntry struct {
	Path    string
	OldPath string
	Added   int
	Deleted int
	Binary  bool
}

func (repo *Repository) StagedNumstat() ([]NumstatEntry, error) {
	// -z keeps non-ASCII paths unquoted; the --no-* flags keep user diff config out of the parse.
	out, err := repo.git("diff", "--cached", "--numstat", "-z",
		"--no-color", "--no-ext-diff", "--no-textconv", "--find-renames",
	)
	if err != nil {
		return nil, fmt.Errorf("read staged numstat: %w", err)
	}
	return parseNumstat(strings.Split(out, "\x00")), nil
}

func parseNumstat(fields []string) []NumstatEntry {
	var entries []NumstatEntry
	for pos := 0; pos < len(fields); {
		entry, width, ok := numstatRecord(fields[pos:])
		pos += width
		if ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

func numstatRecord(fields []string) (entry NumstatEntry, width int, ok bool) {
	const renameWidth = 3
	added, rest, found := strings.Cut(fields[0], "\t")
	if !found {
		return NumstatEntry{}, 1, false
	}
	deleted, path, found := strings.Cut(rest, "\t")
	if !found {
		return NumstatEntry{}, 1, false
	}
	entry = NumstatEntry{Path: path, Binary: added == "-" && deleted == "-"}
	if !entry.Binary {
		var addErr, delErr error
		entry.Added, addErr = strconv.Atoi(added)
		entry.Deleted, delErr = strconv.Atoi(deleted)
		if addErr != nil || delErr != nil {
			return NumstatEntry{}, 1, false
		}
	}
	if path != "" {
		return entry, 1, true
	}
	// A rename record has an empty path; the old and new path are the next two fields.
	if len(fields) < renameWidth {
		return NumstatEntry{}, len(fields), false
	}
	entry.OldPath, entry.Path = fields[1], fields[2]
	return entry, renameWidth, true
}

func (repo *Repository) IsMerging() (bool, error) {
	// Asking git keeps this right in a linked worktree, where MERGE_HEAD is not under the main .git.
	_, err := repo.git("rev-parse", "-q", "--verify", "MERGE_HEAD")
	if err == nil {
		return true, nil
	}
	// With -q an absent ref exits 1 and prints nothing; any other failure is a real one.
	if execErr, ok := errors.AsType[*process.Error](err); ok && execErr.Stderr == "" {
		if exitErr, isExit := errors.AsType[*exec.ExitError](
			execErr.Err,
		); isExit &&
			exitErr.ExitCode() == 1 {
			return false, nil
		}
	}
	return false, fmt.Errorf("read merge state: %w", err)
}
