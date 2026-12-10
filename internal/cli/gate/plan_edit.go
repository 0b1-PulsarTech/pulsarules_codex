package gate

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func narrow(plan gateplan.Plan, only, skip []string) (gateplan.Plan, error) {
	known := make([]string, 0, len(plan))
	for _, step := range plan {
		known = append(known, step.ID)
	}
	for _, id := range slices.Concat(only, skip) {
		if !slices.Contains(known, id) {
			return nil, fmt.Errorf(
				"%w: no step %q (steps: %s)", command.ErrUsage, id, strings.Join(known, ", "),
			)
		}
	}
	for idx := range plan {
		id := plan[idx].ID
		if slices.Contains(skip, id) || len(only) > 0 && !slices.Contains(only, id) {
			plan[idx].Status, plan[idx].Reason = gateplan.StatusSkipped, "skipped by flag"
		}
	}
	return plan, nil
}

func resolveTarget(root, flagged, configured string) (string, error) {
	if name := cmp.Or(flagged, configured); name != "" {
		if gitValue(root, "rev-parse", "--verify", "--quiet", name+"^{commit}") == "" {
			return "", fmt.Errorf("%w: target %q is not a commit", command.ErrUnjudged, name)
		}
		return name, nil
	}
	for _, name := range []string{"main", "master"} {
		if gitValue(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name) != "" {
			return name, nil
		}
	}
	return "", fmt.Errorf(
		"%w: no target branch: pass --target or set gate.target",
		command.ErrUnjudged,
	)
}

func gitValue(dir string, args ...string) string {
	out, err := vcs.RunGit(context.Background(), 0, dir, args...)
	if err != nil {
		return ""
	}
	return out
}
