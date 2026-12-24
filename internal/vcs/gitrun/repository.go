package gitrun

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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
	// Git hands its hooks GIT_WORK_TREE=. against their own directory, and -C would move it.
	gitDir, gitDirErr := filepath.Abs(gitDir)
	workTree, workTreeErr := filepath.Abs(workTree)
	if gitDirErr != nil || workTreeErr != nil {
		return nil
	}
	if !hasHead(gitDir) || !isDir(workTree) || !isInsideWithoutDotGit(dir, workTree) {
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
