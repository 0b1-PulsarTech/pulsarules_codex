package integrate

import (
	"context"
	"errors"
	"fmt"
)

func rebase(ctx context.Context, req Request, found plan) error {
	base, err := git(
		ctx,
		found.branchTree.path,
		"merge-base",
		"refs/heads/"+req.Target,
		"refs/heads/"+req.Branch,
	)
	if err != nil {
		return fmt.Errorf("read merge base: %w", err)
	}
	tip, err := git(ctx, found.branchTree.path, "rev-parse", "--verify", "refs/heads/"+req.Target)
	if err != nil {
		return fmt.Errorf("read target tip: %w", err)
	}
	if base == tip {
		return nil
	}
	_, err = git(ctx, found.branchTree.path, "rebase", "--no-update-refs", "refs/heads/"+req.Target)
	if err == nil {
		return nil
	}
	_, abortErr := git(ctx, found.branchTree.path, "rebase", "--abort")
	return errors.Join(fmt.Errorf("%w onto %s: %w", ErrConflict, req.Target, err), abortErr)
}
