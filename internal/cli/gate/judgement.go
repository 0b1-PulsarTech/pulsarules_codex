package gate

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type judgement struct {
	target    string
	failOn    string
	steps     []string
	skips     []string
	scope     string
	stage     string
	byDefault gateplan.Scope
}

func (judge *judgement) bind(fs *flag.FlagSet, targetFlag string) {
	fs.StringVar(
		&judge.target,
		targetFlag,
		"",
		"target branch `REF` (default: gate.target, else main, else master)",
	)
	fs.StringVar(
		&judge.failOn,
		"fail-on",
		"",
		"lowest governance severity that fails (default: any finding) `info|warning|error`",
	)
	fs.Var(flags.NewRepeatable(&judge.steps), "step", "run only this step `ID` (repeatable)")
	fs.Var(flags.NewRepeatable(&judge.skips), "skip", "skip this step `ID` (repeatable)")
}

func (judge *judgement) check() error {
	if err := finding.ValidateSeverityName(judge.failOn); err != nil {
		return fmt.Errorf("%w: --fail-on: %w", command.ErrUsage, err)
	}
	switch gateplan.Scope(judge.scope) {
	case "", gateplan.ScopeChanged, gateplan.ScopeFull:
		return nil
	}
	return fmt.Errorf("%w: --scope must be changed or full", command.ErrUsage)
}

func (judge *judgement) layers(
	recorded map[gatecfg.Key]gatecfg.Layer, rng string,
) map[gatecfg.Key]gatecfg.Layer {
	layers := maps.Clone(recorded)
	if layers == nil {
		layers = map[gatecfg.Key]gatecfg.Layer{}
	}
	for key, isFlagged := range map[gatecfg.Key]bool{
		gatecfg.KeyFailOn: judge.failOn != "",
		gatecfg.KeyTarget: judge.target != "",
		gatecfg.KeyRange:  rng != "",
		gatecfg.KeyScope:  judge.scope != "",
		gatecfg.KeyStage:  judge.stage != "",
	} {
		if isFlagged {
			layers[key] = gatecfg.LayerFlag
		}
	}
	return layers
}

func (judge *judgement) selects(id string) bool {
	return !slices.Contains(judge.skips, id) &&
		(len(judge.steps) == 0 || slices.Contains(judge.steps, id))
}

func (judge *judgement) dropKey(id string) gatecfg.Key {
	if slices.Contains(judge.skips, id) {
		return gatecfg.KeySkip
	}
	return gatecfg.KeyStep
}

func (judge *judgement) planned(input gateplan.Input) (gateplan.Plan, error) {
	plan := gateplan.Build(input)
	if err := gateplan.CheckOverrides(input, plan); err != nil {
		return nil, unjudged("apply the gate overrides", err)
	}
	if judge.scope != "" && !slices.ContainsFunc(plan, isBuiltinGovernance) {
		return nil, fmt.Errorf(
			"%w: --scope finds no built-in governance step: the config declares its own",
			command.ErrUsage,
		)
	}
	return narrow(plan, judge.steps, judge.skips)
}

func isBuiltinGovernance(step gateplan.Step) bool {
	return step.Kind == gateplan.KindGovernance && step.Source == gateplan.SourceBuiltin
}

func ranScope(plan gateplan.Plan) gateplan.Scope {
	for _, step := range plan {
		if isBuiltinGovernance(step) && step.Status != gateplan.StatusSkipped {
			return gateplan.Scope(step.Options["scope"])
		}
	}
	return ""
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
		byFlag := gateplan.Origin{Layer: gatecfg.LayerFlag, Key: gatecfg.KeyStep}
		switch {
		case slices.Contains(skip, id):
			byFlag.Key = gatecfg.KeySkip
		case len(only) == 0 || slices.Contains(only, id):
			continue
		}
		plan[idx].Status, plan[idx].Reason = gateplan.StatusSkipped, "skipped by flag"
		if !slices.Contains(plan[idx].Origin, byFlag) {
			plan[idx].Origin = append(plan[idx].Origin, byFlag)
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
