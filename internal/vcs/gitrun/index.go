package gitrun

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

const indexVariable = "GIT_INDEX_FILE"

func selectors() []string {
	// An inherited repository selector would point git at another repository.
	return []string{
		"GIT_DIR", "GIT_WORK_TREE", indexVariable, "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
	}
}

func InheritedIndex(root string) string {
	// Git hands its hooks the index being committed: a temporary one for commit -a and -- path.
	index := os.Getenv(indexVariable)
	if index == "" {
		return ""
	}
	// Git sets a relative path against the hook's directory, which is not always the project.
	index, err := filepath.Abs(index)
	if err != nil {
		return ""
	}
	parent := filepath.Dir(index)
	// Nothing can be read behind an absent directory or a .git that is a file.
	//nolint:gosec // G703: the path is git's own variable and is only stat'ed.
	if stat, statErr := os.Stat(parent); statErr != nil || !stat.IsDir() {
		return ""
	}
	// A git dir holds HEAD, so an index beside no HEAD is one the caller placed itself.
	//nolint:gosec // G703: the path is git's own variable and is only stat'ed.
	if _, headErr := os.Stat(filepath.Join(parent, "HEAD")); headErr != nil {
		return index
	}
	const timeout = 2 * time.Second
	gitDir, err := Call{
		Dir: root, Timeout: timeout, Args: []string{"rev-parse", "--absolute-git-dir"},
	}.Run(context.Background())
	if err != nil || !sameDir(parent, gitDir) {
		return ""
	}
	return index
}

func sameDir(first, second string) bool {
	//nolint:gosec // G703: the paths are only compared by identity.
	left, leftErr := os.Stat(first)
	//nolint:gosec // G703: the paths are only compared by identity.
	right, rightErr := os.Stat(second)
	return leftErr == nil && rightErr == nil && os.SameFile(left, right)
}
