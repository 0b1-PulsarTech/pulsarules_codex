package prepush

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process/cleanup"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func sweepDeadCheckouts(root string) {
	listed, err := vcs.RunGit(
		context.Background(), checkoutTimeout, root, "worktree", "list", "--porcelain",
	)
	if err != nil {
		return
	}
	for line := range strings.Lines(listed) {
		dir, isWorktree := strings.CutPrefix(strings.TrimSpace(line), "worktree ")
		if isWorktree && isDeadCheckout(filepath.FromSlash(dir)) {
			// A leftover that cannot go now is tried again by the next run.
			if unregister(root, dir) == nil {
				_ = os.RemoveAll(filepath.Dir(dir))
			}
		}
	}
}

func isDeadCheckout(dir string) bool {
	rest, isOurs := strings.CutPrefix(filepath.Base(filepath.Dir(dir)), checkoutPrefix)
	owner, suffix, _ := strings.Cut(rest, "-")
	pid, err := strconv.Atoi(owner)
	// Only digits follow the pid, which a worktree the user named is unlikely to have.
	_, suffixErr := strconv.ParseUint(suffix, 10, 64)
	return isOurs && errors.Join(err, suffixErr) == nil && filepath.Base(dir) == checkoutDir &&
		!cleanup.IsAlive(pid)
}
