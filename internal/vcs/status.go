package vcs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Change struct {
	Path      string
	OldPath   string
	Extension string
	Staging   byte
	Worktree  byte
	Staged    bool
}

type Status struct {
	Changes []Change
}

func (change Change) ReadsIndex() bool {
	// A conflicted path has no single staged content, and no commit can take it.
	pair := string([]byte{change.Staging, change.Worktree})
	isConflicted := strings.Contains(pair, "U") || pair == "AA" || pair == "DD"
	return change.Staged && change.Worktree != ' ' && !isConflicted &&
		!strings.Contains(change.Path, "\n")
}

func (status Status) IsClean() bool {
	return len(status.Changes) == 0
}

func (status Status) Extensions() map[string]bool {
	exts := make(map[string]bool, len(status.Changes))
	for _, change := range status.Changes {
		exts[change.Extension] = true
	}
	return exts
}

func (repo *Repository) WorktreeStatus() (Status, error) {
	const statusTimeout = 30 * time.Second
	// --no-optional-locks keeps a background run from rewriting the user's index.
	// A whole-tree untracked listing on a large repo outlasts the 2s default.
	out, err := repo.gitWithin(statusTimeout, "--no-optional-locks",
		"status", "--porcelain", "-z", "--untracked-files=all")
	if err != nil {
		return Status{}, fmt.Errorf("read worktree status: %w", err)
	}
	return parseStatus(out), nil
}

func (repo *Repository) StatusSince(base string) (Status, error) {
	status, err := repo.WorktreeStatus()
	if err != nil || base == headRef {
		return status, err
	}
	committed, err := repo.ChangesSince(base)
	if err != nil {
		return Status{}, err
	}
	for _, change := range committed {
		isListed := slices.ContainsFunc(status.Changes, func(have Change) bool {
			return have.Path == change.Path
		})
		if !isListed {
			status.Changes = append(status.Changes, change)
		}
	}
	return status, nil
}

func (repo *Repository) IsShallow() (bool, error) {
	out, err := repo.git("rev-parse", "--is-shallow-repository")
	if err != nil {
		return false, fmt.Errorf("read shallow state: %s", gitReason(err))
	}
	return out == "true", nil
}

func (repo *Repository) RootSubjects() ([]string, error) {
	// A shallow clone cuts commits off; they look like roots but are not.
	const rootTimeout = 10 * time.Second
	cut, err := repo.shallowBoundary()
	if err != nil {
		return nil, err
	}
	out, err := repo.gitWithin(
		rootTimeout,
		"log",
		"--max-parents=0",
		"--root",
		"--no-show-signature",
		"--format=%H %s",
		"HEAD",
	)
	if err != nil {
		if isEmptyRepoError(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read root commits: %s", gitReason(err))
	}
	var subjects []string
	for line := range strings.SplitSeq(out, "\n") {
		hash, subject, _ := strings.Cut(line, " ")
		if hash != "" && !cut[hash] {
			subjects = append(subjects, subject)
		}
	}
	return subjects, nil
}

func (repo *Repository) shallowBoundary() (map[string]bool, error) {
	where, err := repo.git("rev-parse", "--git-path", "shallow")
	if err != nil {
		return nil, fmt.Errorf("locate shallow file: %s", gitReason(err))
	}
	if !filepath.IsAbs(where) {
		where = filepath.Join(repo.root, where)
	}
	//nolint:gosec // G304: the path comes from git itself.
	content, err := os.ReadFile(where)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read shallow file: %w", err)
	}
	cut := map[string]bool{}
	for line := range strings.SplitSeq(string(content), "\n") {
		cut[strings.TrimSpace(line)] = true
	}
	return cut, nil
}

func (repo *Repository) AuthorEmail() (string, error) {
	return repo.identityEmail("GIT_AUTHOR_IDENT")
}

func (repo *Repository) CommitterEmail() (string, error) {
	return repo.identityEmail("GIT_COMMITTER_IDENT")
}

func (repo *Repository) identityEmail(variable string) (string, error) {
	out, err := repo.git("var", variable)
	if err != nil {
		return "", fmt.Errorf("read %s: %s", variable, gitReason(err))
	}
	email, found := emailOf(out)
	if !found {
		// The ident holds the name, which may be a private term: name only the variable.
		return "", fmt.Errorf("parse %s: no email in the ident", variable)
	}
	return email, nil
}

func emailOf(ident string) (string, bool) {
	_, rest, _ := strings.Cut(ident, "<")
	email, _, found := strings.Cut(rest, ">")
	if !found {
		return "", false
	}
	return email, true
}
