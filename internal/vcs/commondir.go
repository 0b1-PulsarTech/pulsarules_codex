package vcs

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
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
