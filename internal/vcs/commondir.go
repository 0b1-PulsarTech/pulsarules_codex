package vcs

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

var ErrGitNotFound = errors.New("vcs: git executable not found")

func CommonDir(dir string) (string, error) {
	out, err := runGit(dir, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", classifyCommonDir(err)
	}
	if out == "" {
		return "", fmt.Errorf("read git common dir: %w: empty path", ErrNoRepository)
	}
	// In a linked worktree dir/.git is a file, and git prints the path relative or absolute.
	if filepath.IsAbs(out) {
		return out, nil
	}
	return filepath.Join(dir, out), nil
}

func SameRepository(first, second string) bool {
	left, leftErr := resolvedCommonDir(first)
	right, rightErr := resolvedCommonDir(second)
	return leftErr == nil && rightErr == nil && left == right
}

func resolvedCommonDir(dir string) (string, error) {
	gitDir, err := CommonDir(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(gitDir)
	if err != nil {
		return "", fmt.Errorf("resolve git common dir: %w", err)
	}
	return resolved, nil
}

func classifyCommonDir(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("read git common dir: %w: %w", ErrGitNotFound, err)
	}
	// Only git's own "nowhere in a repository" wording; a broken gitdir pointer reads differently.
	if gitErr, ok := errors.AsType[*process.Error](err); ok &&
		strings.Contains(gitErr.Stderr, "not a git repository (or any") {
		return fmt.Errorf("read git common dir: %w: %w", ErrNoRepository, err)
	}
	return fmt.Errorf("read git common dir: %w", err)
}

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
	bases := repo.trunkBases()
	if shared, err := repo.MergeBase(other); err == nil {
		bases = append(bases, shared)
	}
	return repo.nearest(bases)
}

func (repo *Repository) TrunkBase() (string, error) {
	return repo.nearest(repo.trunkBases())
}

func (repo *Repository) trunkBases() []string {
	refs := []string{"origin/HEAD", "origin/main", "origin/master", "main", "master"}
	bases := make([]string, 0, len(refs))
	for _, ref := range refs {
		bases = append(bases, repo.refBases(ref)...)
	}
	return bases
}

func (repo *Repository) nearest(bases []string) (string, error) {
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
