package gate

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (judge judgement) planned(input gateplan.Input) (gateplan.Plan, error) {
	plan := gateplan.Build(input)
	if err := gateplan.CheckOverrides(input, plan); err != nil {
		return nil, unjudged("apply the gate overrides", err)
	}
	return narrow(plan, judge.steps, judge.skips)
}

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
		flag := gateplan.Origin{Layer: gatecfg.LayerFlag, Key: gatecfg.KeyStep}
		switch {
		case slices.Contains(skip, id):
			flag.Key = gatecfg.KeySkip
		case len(only) == 0 || slices.Contains(only, id):
			continue
		}
		plan[idx].Status, plan[idx].Reason = gateplan.StatusSkipped, "skipped by flag"
		if !slices.Contains(plan[idx].Origin, flag) {
			plan[idx].Origin = append(plan[idx].Origin, flag)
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
