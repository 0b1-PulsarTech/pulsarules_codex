package vcs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func runGit(dir string, args ...string) (string, error) {
	const gitTimeout = 2 * time.Second
	// A hung git (e.g. a credential prompt) must not block the pipeline.
	return runGitWithin(gitTimeout, dir, args...)
}

func runGitWithin(timeout time.Duration, dir string, args ...string) (string, error) {
	return RunGit(context.Background(), timeout, dir, args...)
}

func RunGit(
	ctx context.Context,
	timeout time.Duration,
	dir string,
	args ...string,
) (string, error) {
	full := append([]string{"-C", dir}, args...)
	// Shell out to git: this package must match git's own status, rename and listing output.
	result, err := process.Run(ctx, process.Command{
		Name:    "git",
		Args:    full,
		Timeout: timeout,
		// Git translates diagnostics per locale; LC_ALL=C keeps stderr in
		// the language isEmptyRepoError's match was written against.
		// A replace ref must not hide what a push would publish.
		Env: []string{"LC_ALL=C", "GIT_NO_REPLACE_OBJECTS=1"},
		// An inherited repository selector would point git at another repository.
		DropEnv: []string{
			"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
		},
	})
	if err != nil {
		return "", err
	}
	return strings.TrimRight(result.Stdout, "\n"), nil
}

func isEmptyRepoError(err error) bool {
	execErr, ok := errors.AsType[*process.Error](err)
	return ok && strings.Contains(execErr.Stderr, "does not have any commits yet")
}

const DefaultRange = "@{upstream}..HEAD"

func (repo *Repository) revArgs(rng string) (revs []string, note string) {
	// Only the default range may fall back: a branch not yet published has no upstream.
	explicit := []string{"--end-of-options", rng}
	if rng != DefaultRange {
		return explicit, ""
	}
	// A local upstream (git branch --track main) is not published, so it bounds nothing.
	upstream, err := runGit(repo.root, "rev-parse", "--symbolic-full-name", "@{upstream}")
	if err == nil && strings.HasPrefix(upstream, "refs/remotes/") {
		return explicit, ""
	}
	if err == nil {
		return repo.unpublished("upstream is not a remote: read HEAD --not --remotes")
	}
	return repo.unpublished("no upstream: read HEAD --not --remotes")
}

func (repo *Repository) unpublished(note string) (revs []string, text string) {
	remotes, err := runGit(
		repo.root,
		"for-each-ref",
		"--count=1",
		"--format=%(refname)",
		"refs/remotes",
	)
	if err == nil && remotes != "" {
		return []string{"HEAD", "--not", "--remotes"}, note
	}
	return []string{"HEAD"}, "no upstream and no remotes: read the whole history"
}

func (repo *Repository) RangeNote(rng string) string {
	_, note := repo.revArgs(rng)
	return note
}

func gitReason(err error) string {
	execErr, ok := errors.AsType[*process.Error](err)
	if !ok {
		return err.Error()
	}
	// The wrapped error carries the argv and the repo path; only git's fatal lines are safe to show.
	var reasons []string
	for line := range strings.SplitSeq(execErr.Stderr, "\n") {
		if strings.HasPrefix(line, "fatal:") {
			reasons = append(reasons, line)
		}
	}
	if len(reasons) == 0 {
		return execErr.Err.Error()
	}
	return strings.Join(reasons, "; ")
}

type Base struct {
	Ref     string
	Commit  string
	Commits int
}

func (repo *Repository) TrunkBase() (Base, error) {
	branch, err := repo.CurrentBranch()
	if err != nil {
		return Base{}, err
	}
	var best Base
	for _, ref := range []string{
		"remotes/origin/HEAD", "remotes/origin/main", "remotes/origin/master",
		"remotes/origin/develop",
		"heads/main", "heads/master", "heads/develop",
	} {
		// The checked-out trunk is its own base, which would hide what origin does not have yet.
		if best.Commit != "" && ref == "heads/"+branch {
			continue
		}
		base, baseErr := repo.BaseOf("refs/" + ref)
		if errors.Is(baseErr, errUnrelated) && repo.isShallow() {
			// The trunk is there but the clone cut its history, so another ref cannot stand in.
			return Base{}, baseErr
		}
		if errors.Is(baseErr, ErrNoBase) {
			continue
		}
		if baseErr != nil {
			return Base{}, baseErr
		}
		if best.Commit == "" || base.Commits < best.Commits {
			best = base
		}
	}
	if best.Commit == "" {
		return Base{}, fmt.Errorf("read trunk base: %w", ErrNoBase)
	}
	return best, nil
}

func (repo *Repository) BaseOf(rev string) (Base, error) {
	name := strings.TrimPrefix(strings.TrimPrefix(rev, "refs/heads/"), "refs/remotes/")
	tip, err := repo.readBase(
		"rev-parse",
		"--verify",
		"--quiet",
		"--end-of-options",
		rev+"^{commit}",
	)
	if err != nil {
		return Base{}, fmt.Errorf("resolve %s: %w", name, err)
	}
	// Not --fork-point: a commit the reflog says the trunk once held would count as merged.
	commit, err := repo.readBase("merge-base", tip, headRef)
	if errors.Is(err, ErrNoBase) {
		err = errUnrelated
	}
	if err != nil {
		return Base{}, fmt.Errorf("find the merge base with %s: %w", name, err)
	}
	commits, err := repo.commitsSince(commit)
	if err != nil {
		return Base{}, err
	}
	return Base{Ref: name, Commit: commit, Commits: commits}, nil
}
