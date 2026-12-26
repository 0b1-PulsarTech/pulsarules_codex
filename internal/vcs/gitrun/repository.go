package gitrun

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const (
	gitDirVariable   = "GIT_DIR"
	workTreeVariable = "GIT_WORK_TREE"
)

func inheritedRepository(dir string) []string {
	gitDir, workTree := os.Getenv(gitDirVariable), os.Getenv(workTreeVariable)
	if gitDir == "" || workTree == "" {
		return nil
	}
	// Git rewrites it to "." for a commit, but push keeps it as typed and then moves into the
	// work tree, where any other relative value names a different directory.
	if workTree != "." && !filepath.IsAbs(workTree) {
		return nil
	}
	// The "." is against the hook's own directory, and -C would move it.
	gitDir, gitDirErr := filepath.Abs(gitDir)
	workTree, workTreeErr := filepath.Abs(workTree)
	if gitDirErr != nil || workTreeErr != nil {
		return nil
	}
	if !hasHead(gitDir) || !disk.IsDir(workTree) || !isInsideWithoutDotGit(dir, workTree) {
		return nil
	}
	return []string{gitDirVariable + "=" + gitDir, workTreeVariable + "=" + workTree}
}

func isInsideWithoutDotGit(dir, workTree string) bool {
	current, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	// Git follows a linked directory, so the walk climbs the physical path.
	if current, err = filepath.EvalSymlinks(current); err != nil {
		return false
	}
	for {
		// A .git on the way names another repository: a submodule, a linked worktree, a clone.
		if _, err = os.Lstat(filepath.Join(current, ".git")); !errors.Is(err, fs.ErrNotExist) {
			return false
		}
		if sameDir(current, workTree) {
			return true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false
		}
		current = parent
	}
}
