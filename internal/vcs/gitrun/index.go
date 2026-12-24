package gitrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const indexVariable = "GIT_INDEX_FILE"

var ErrLooseIndex = errors.New("index file outside every git dir, unset " + indexVariable)

func selectors() []string {
	// An inherited repository selector would point git at another repository.
	return []string{
		"GIT_DIR", "GIT_WORK_TREE", indexVariable, "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
	}
}

func InheritedIndex(root string) (string, error) {
	// Git hands its hooks the index being committed: a temporary one for commit -a and -- path.
	index := os.Getenv(indexVariable)
	if index == "" {
		return "", nil
	}
	// Git sets a relative path against the hook's directory, which is not always the project.
	index, err := filepath.Abs(index)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", indexVariable, err)
	}
	parent := filepath.Dir(index)
	// Nothing can be read behind an absent directory or a .git that is a file.
	if !isDir(parent) {
		return "", nil
	}
	const timeout = 2 * time.Second
	gitDir, err := Call{
		Dir: root, Timeout: timeout, Args: []string{"rev-parse", "--absolute-git-dir"},
	}.Run(context.Background())
	if err != nil {
		return "", fmt.Errorf("find the git dir: %w", err)
	}
	if sameDir(parent, gitDir) {
		return index, nil
	}
	// A git dir holds HEAD: this index belongs to the repository whose commit ran the hook.
	if hasHead(parent) {
		return "", nil
	}
	// Judging the repository's own index instead would pass content it never read.
	return "", fmt.Errorf("%w: %s", ErrLooseIndex, index)
}

func hasHead(gitDir string) bool {
	//nolint:gosec // G703: the path is git's own variable and is only stat'ed.
	_, err := os.Stat(filepath.Join(gitDir, "HEAD"))
	return err == nil
}

func isDir(path string) bool {
	//nolint:gosec // G703: the path is git's own variable and is only stat'ed.
	stat, err := os.Stat(path)
	return err == nil && stat.IsDir()
}

func sameDir(first, second string) bool {
	//nolint:gosec // G703: the paths are only compared by identity.
	left, leftErr := os.Stat(first)
	//nolint:gosec // G703: the paths are only compared by identity.
	right, rightErr := os.Stat(second)
	return leftErr == nil && rightErr == nil && os.SameFile(left, right)
}
