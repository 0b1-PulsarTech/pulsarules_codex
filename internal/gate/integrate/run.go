package integrate

import (
	"cmp"
	"context"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

type Prepared struct {
	found plan
	out   Outcome
}

func Preflight(ctx context.Context, req Request) error {
	_, err := preflight(ctx, req)
	return err
}

func Steps(req Request) []string {
	steps := []string{
		"backup refs/heads/" + req.Branch,
		"backup refs/heads/" + req.Target,
	}
	if cmp.Or(req.Strategy, StrategyRebase) == StrategyRebase {
		steps = append(steps, "rebase "+req.Branch+" onto "+req.Target)
	}
	steps = append(steps, "merge --no-ff "+req.Branch+" into "+req.Target)
	if req.RemoveWorktree {
		steps = append(steps, "remove the worktree of "+req.Branch)
	}
	return steps
}

func Prepare(ctx context.Context, req Request) (Prepared, error) {
	found, err := preflight(ctx, req)
	if err != nil {
		return Prepared{}, err
	}
	prep := Prepared{found: found, out: Outcome{Count: found.count}}
	for _, branch := range []string{req.Branch, req.Target} {
		ref, backupErr := backup(ctx, found.targetTree.path, branch)
		if backupErr != nil {
			return prep, backupErr
		}
		prep.out.Backups = append(prep.out.Backups, ref)
	}
	if cmp.Or(req.Strategy, StrategyRebase) == StrategyRebase {
		if err = rebase(ctx, req, found); err != nil {
			return prep, fmt.Errorf("rebase %s: %w", req.Branch, err)
		}
	}
	return prep, nil
}

func (prep Prepared) Backups() []string {
	return prep.out.Backups
}

func (prep Prepared) Finish(ctx context.Context, req Request) (Outcome, error) {
	out := prep.out
	count, err := countAhead(ctx, req)
	if err != nil {
		return out, err
	}
	out.Count = count
	message := renderMessage(cmp.Or(req.Message, gatecfg.DefaultMergeMessage), req, out.Count)
	if err = merge(ctx, req, prep.found, message); err != nil {
		return out, fmt.Errorf("merge %s: %w", req.Branch, err)
	}
	if req.RemoveWorktree {
		if warning := removeOwnWorktree(ctx, prep.found); warning != "" {
			out.Warnings = append(out.Warnings, warning)
		}
	}
	return out, nil
}

func Run(ctx context.Context, req Request) (Outcome, error) {
	prep, err := Prepare(ctx, req)
	if err != nil {
		return prep.out, err
	}
	return prep.Finish(ctx, req)
}
