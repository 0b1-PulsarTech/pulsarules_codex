package vcs

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const porcelainPrefixLength = 3

func parseStatus(out string) Status {
	fields := strings.Split(out, "\x00")
	changes := make([]Change, 0, len(fields))
	for pos := 0; pos < len(fields); pos++ {
		entry := fields[pos]
		if len(entry) < porcelainPrefixLength {
			continue
		}
		oldPath := ""
		// -z renders a rename or copy as "XY new" then the old path as its own field.
		if isPairEntry(entry) && pos+1 < len(fields) {
			pos++
			oldPath = fields[pos]
		}
		changes = append(changes, newChange(entry, oldPath))
	}
	return Status{Changes: changes}
}

func isPairEntry(entry string) bool {
	return strings.ContainsAny(entry[:2], "RC")
}

func newChange(entry, oldPath string) Change {
	staging, worktree := entry[0], entry[1]
	// Two status bytes and a separating space.
	path := entry[porcelainPrefixLength:]
	return Change{
		Path:      path,
		OldPath:   oldPath,
		Extension: language.Extension(path),
		Staging:   staging,
		Worktree:  worktree,
		Staged:    staging != ' ' && staging != '?',
	}
}

type LineRange struct {
	Start int
	End   int
}

type ChangedLines map[string][]LineRange

func (changed ChangedLines) Keeps(file string, line int) bool {
	ranges, listed := changed[file]
	if !listed || line <= 0 {
		return true
	}
	for _, span := range ranges {
		if line >= span.Start && line <= span.End {
			return true
		}
	}
	return false
}

func (repo *Repository) ChangedLines() (ChangedLines, error) {
	const diffTimeout = 30 * time.Second
	// With no commit there is nothing to diff against, so every line counts as changed.
	if !repo.hasHead() {
		return ChangedLines{}, nil
	}
	out, err := runGitWithin(diffTimeout, repo.root, "--no-optional-locks",
		"diff", "-U0", "--no-color", "--no-ext-diff", "--no-renames",
		"--src-prefix=a/", "--dst-prefix=b/", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("read changed lines: %w", err)
	}
	return parseChangedLines(out), nil
}

func parseChangedLines(diff string) ChangedLines {
	changed := ChangedLines{}
	file := ""
	for line := range strings.SplitSeq(diff, "\n") {
		if path, isHeader := strings.CutPrefix(line, "+++ "); isHeader {
			file = strings.TrimPrefix(path, "b/")
			if path == "/dev/null" {
				file = ""
			} else {
				changed[file] = nil
			}
			continue
		}
		if span, ok := hunkRange(line); ok && file != "" {
			changed[file] = append(changed[file], span)
		}
	}
	return changed
}

func hunkRange(line string) (LineRange, bool) {
	header, isHunk := strings.CutPrefix(line, "@@ -")
	if !isHunk {
		return LineRange{}, false
	}
	_, added, found := strings.Cut(header, " +")
	if !found {
		return LineRange{}, false
	}
	added, _, _ = strings.Cut(added, " ")
	startText, countText, hasCount := strings.Cut(added, ",")
	start, err := strconv.Atoi(startText)
	if err != nil {
		return LineRange{}, false
	}
	count := 1
	if hasCount {
		if count, err = strconv.Atoi(countText); err != nil {
			return LineRange{}, false
		}
	}
	if count == 0 {
		return LineRange{}, false
	}
	return LineRange{Start: start, End: start + count - 1}, true
}

func (repo *Repository) hasHead() bool {
	_, err := runGit(repo.root, "rev-parse", "--verify", "--quiet", "HEAD")
	return err == nil
}
