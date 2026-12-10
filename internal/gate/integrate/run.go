package integrate

import (
	"cmp"
	"context"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func Run(ctx context.Context, req Request) (Outcome, error) {
	found, err := preflight(ctx, req)
	if err != nil {
		return Outcome{}, err
	}
	out := Outcome{Count: found.count}
	for _, branch := range []string{req.Branch, req.Target} {
		ref, backupErr := backup(ctx, found.targetTree.path, branch)
		if backupErr != nil {
			return out, backupErr
		}
		out.Backups = append(out.Backups, ref)
	}
	if cmp.Or(req.Strategy, StrategyRebase) == StrategyRebase {
		if err = rebase(ctx, req, found); err != nil {
			return out, fmt.Errorf("rebase %s: %w", req.Branch, err)
		}
	}
	if out.Count, err = countAhead(ctx, req); err != nil {
		return out, err
	}
	message := renderMessage(cmp.Or(req.Message, gatecfg.DefaultMergeMessage), req, out.Count)
	if err = merge(ctx, req, found, message); err != nil {
		return out, fmt.Errorf("merge %s: %w", req.Branch, err)
	}
	if req.RemoveWorktree {
		if warning := removeOwnWorktree(ctx, found); warning != "" {
			out.Warnings = append(out.Warnings, warning)
		}
	}
	return out, nil
}
