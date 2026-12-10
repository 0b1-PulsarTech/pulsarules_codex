package integrate

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func renderMessage(template string, req Request, count int) string {
	return strings.NewReplacer(
		"{branch}", req.Branch,
		"{target}", req.Target,
		"{count}", strconv.Itoa(count),
	).Replace(template)
}

func merge(ctx context.Context, req Request, found plan, message string) error {
	dir := found.targetTree.path
	// The merge commit runs the repository's own hooks; --no-verify is never passed.
	_, err := git(ctx, dir, "merge", "--no-ff", "-m", message, "refs/heads/"+req.Branch)
	if err == nil {
		return nil
	}
	if _, headErr := git(ctx, dir, "rev-parse", "-q", "--verify", "MERGE_HEAD"); headErr != nil {
		return fmt.Errorf("%w: %w", ErrMergeFailed, err)
	}
	_, abortErr := git(ctx, dir, "merge", "--abort")
	return errors.Join(fmt.Errorf("%w: %w", ErrMergeFailed, err), abortErr)
}
