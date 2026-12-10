package integrate

import "errors"

type Strategy string

const (
	StrategyRebase Strategy = "rebase"
	StrategyMerge  Strategy = "merge"
)

var (
	ErrDirty           = errors.New("working tree is dirty")
	ErrWrongBranch     = errors.New("worktree is on another branch")
	ErrDetached        = errors.New("head is detached")
	ErrNotCheckedOut   = errors.New("target branch is not checked out")
	ErrNoCommits       = errors.New("branch has no commits over the target")
	ErrInProgress      = errors.New("a rebase or merge is in progress")
	ErrConflict        = errors.New("rebase conflict")
	ErrMergeFailed     = errors.New("merge failed")
	ErrBranchWorktrees = errors.New("branch is not checked out in exactly this one worktree")
)

type Request struct {
	Dir            string
	Branch         string
	Target         string
	Strategy       Strategy
	Message        string
	RemoveWorktree bool
}

type Outcome struct {
	Backups  []string
	Warnings []string
	Count    int
}
