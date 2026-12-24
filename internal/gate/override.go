package gate

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

var ErrUnconfigured = errors.New("unconfigured")

func (input Input) withoutDisabledGovernance() Input {
	for _, off := range input.Disable {
		if off.ID == string(KindGovernance) && input.GoLint.CoveredBy != "" {
			input.GoLint.CoveredBy, input.GoLint.Covered = "", nil
			input.GoLint.Uncovered = Origin{Layer: off.Layer, Key: gatecfg.KeyDisable}
		}
	}
	return input
}

func (input Input) disable(plan Plan) {
	for _, off := range input.Disable {
		for idx, step := range plan {
			if !gatecfg.Names(off.ID, step.ID) {
				continue
			}
			plan[idx].Status, plan[idx].Reason = StatusSkipped, "disabled: "+off.Reason
			plan[idx].Origin = append(
				step.Origin,
				Origin{Layer: off.Layer, Key: gatecfg.KeyDisable},
			)
		}
	}
}

func CheckOverrides(input Input, plan Plan) error {
	for _, off := range input.Disable {
		if err := checkTarget(plan, "gate.disable", off.ID, off.Layer); err != nil {
			return err
		}
	}
	_, changes := input.Steps.Split()
	for _, change := range changes {
		if err := checkAdjustment(plan, change); err != nil {
			return err
		}
	}
	return nil
}

func checkAdjustment(plan Plan, change gatecfg.Step) error {
	if err := checkTarget(plan, "gate.steps", change.ID, change.Layer); err != nil {
		return fmt.Errorf("%w: a new step needs a kind", err)
	}
	isDeclared := slices.ContainsFunc(plan, func(step Step) bool {
		return step.Source != SourceBuiltin && gatecfg.Names(change.ID, step.ID)
	})
	builtins := []Kind{KindGovernance, KindHistory, KindValidate, KindLeak}
	touchesCommand := len(change.Run)+len(change.Args)+len(change.Dir+change.Decoder) > 0
	if !isDeclared && slices.Contains(builtins, Kind(change.ID)) &&
		(touchesCommand || change.Optional) {
		return fmt.Errorf(
			"%w: gate.steps in the %s file: built-in step %q takes only env and timeout",
			ErrUnconfigured,
			change.Layer,
			change.ID,
		)
	}
	return nil
}

func checkTarget(plan Plan, field, id string, layer gatecfg.Layer) error {
	isPlanned := slices.ContainsFunc(
		plan,
		func(step Step) bool { return gatecfg.Names(id, step.ID) },
	)
	// These two built-ins come and go with a setting, and a user file speaks for every repository.
	isOptional := id == string(KindValidate) || id == string(KindLeak)
	if isPlanned || isOptional || layer == gatecfg.LayerUser && isProfileID(id) {
		return nil
	}
	ids := make([]string, 0, len(plan))
	for _, step := range plan {
		ids = append(ids, step.ID)
	}
	return fmt.Errorf("%w: %s in the %s file names no step %q (steps: %s)",
		ErrUnconfigured, field, layer, id, strings.Join(ids, ", "))
}

func isProfileID(id string) bool {
	base, _, _ := strings.Cut(id, "@")
	for _, kind := range []Kind{KindBuild, KindTest, KindLint} {
		isOfKind := func(entry profile) bool { return base == string(entry.lang)+"-"+string(kind) }
		if base == string(kind) || slices.ContainsFunc(profiles(), isOfKind) {
			return true
		}
	}
	return false
}

func (input Input) addGateEnv(plan Plan, changes gatecfg.Steps) {
	var gateEnv []string
	origins := make([]Origin, 0, len(input.Env))
	for _, set := range input.Env {
		gateEnv = mergeEnv(gateEnv, set.Env)
		origins = append(origins, Origin{Layer: set.Layer, Key: gatecfg.KeyGateEnv})
	}
	for idx, step := range plan {
		isGivenCommand := slices.ContainsFunc(changes, func(change gatecfg.Step) bool {
			return len(change.Run) > 0 && gatecfg.Names(change.ID, step.ID)
		})
		// A built-in runs this binary and a step with no command runs nothing.
		if len(gateEnv) == 0 || step.Source == SourceBuiltin ||
			len(step.Run) == 0 && !isGivenCommand {
			continue
		}
		// The user's value beats a profile's own; a step the user declared keeps its own.
		base, over := gateEnv, step.Env
		if step.Source == SourceDefault {
			base, over = step.Env, gateEnv
		}
		plan[idx].Env = slices.Clone(mergeEnv(base, over))
		plan[idx].Origin = append(step.Origin, origins...)
	}
}
