package vcs

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func (repo *Repository) MergeBase(other *Repository) (string, error) {
	head, err := runGit(other.root, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read other head: %w", err)
	}
	base, err := runGit(repo.root, "merge-base", "HEAD", head)
	if err != nil {
		return "", fmt.Errorf("read merge base: %w", err)
	}
	return base, nil
}

var ErrNoBase = errors.New("vcs: no base commit found")

func (repo *Repository) NearestBase(other *Repository) (string, error) {
	var bases []string
	if shared, err := repo.MergeBase(other); err == nil {
		bases = append(bases, shared)
	}
	for _, ref := range []string{"origin/HEAD", "origin/main", "origin/master", "main", "master"} {
		bases = append(bases, repo.refBases(ref)...)
	}
	best, fewest := "", -1
	for _, base := range bases {
		count, err := repo.commitsSince(base)
		if err == nil && (fewest < 0 || count < fewest) {
			best, fewest = base, count
		}
	}
	if best == "" {
		return "", fmt.Errorf("read nearest base: %w", ErrNoBase)
	}
	return best, nil
}

func (repo *Repository) refBases(ref string) []string {
	_, err := runGit(repo.root, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return nil
	}
	var bases []string
	// The fork point reads the reflog, so it can be absent where the plain merge base is not.
	for _, args := range [][]string{{"--fork-point", ref}, {ref, "HEAD"}} {
		base, baseErr := runGit(repo.root, append([]string{"merge-base"}, args...)...)
		if baseErr == nil && base != "" {
			bases = append(bases, base)
		}
	}
	return bases
}

func (repo *Repository) commitsSince(base string) (int, error) {
	out, err := runGit(repo.root, "rev-list", "--count", base+"..HEAD")
	if err != nil {
		return 0, fmt.Errorf("count commits since %s: %w", base, err)
	}
	count, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("parse commit count %q: %w", out, err)
	}
	return count, nil
}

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
