package vcs

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitrun"
)

var ErrGitNotFound = errors.New("vcs: git executable not found")

func Open(dir string) (*Repository, error) {
	root, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("open repository: %w: %w", ErrNoRepository, err)
	}
	if root == "" {
		return nil, fmt.Errorf("open repository: %w: empty toplevel", ErrNoRepository)
	}
	index, err := gitrun.InheritedIndex(root)
	if err != nil {
		return nil, fmt.Errorf("open repository: %w", err)
	}
	return &Repository{root: root, index: index}, nil
}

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
	base, err := repo.git("merge-base", "HEAD", head)
	if err != nil {
		return "", fmt.Errorf("read merge base: %w", err)
	}
	return base, nil
}

var (
	ErrNoBase    = errors.New("vcs: no base commit found")
	errUnrelated = fmt.Errorf("%w: the histories share no commit", ErrNoBase)
)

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
		count, err := repo.commitsSince(base, headRef)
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
	_, err := repo.git("rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return nil
	}
	var bases []string
	// The fork point reads the reflog, so it can be absent where the plain merge base is not.
	for _, args := range [][]string{{"--fork-point", ref}, {ref, "HEAD"}} {
		base, baseErr := repo.git(append([]string{"merge-base"}, args...)...)
		if baseErr == nil && base != "" {
			bases = append(bases, base)
		}
	}
	return bases
}

func (repo *Repository) commitsSince(base, head string) (int, error) {
	out, err := repo.gitWithin(baseTimeout, "rev-list", "--count", base+".."+head)
	if err != nil {
		return 0, fmt.Errorf("count commits since %s: %w", base, err)
	}
	count, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("parse commit count %q: %w", out, err)
	}
	return count, nil
}

// A machine busy with other sessions outlasts the 2s default, and a lost base hides commits.
const baseTimeout = 30 * time.Second

func (repo *Repository) readBase(args ...string) (string, error) {
	out, err := repo.gitWithin(baseTimeout, args...)
	// Both commands exit 1 for "there is none"; any other failure is git's own.
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		return "", ErrNoBase
	}
	return out, err
}

func (repo *Repository) isShallow() bool {
	shallow, err := repo.IsShallow()
	return err != nil || shallow
}
