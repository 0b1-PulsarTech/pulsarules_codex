package gate

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func (input Input) addGateEnv(plan Plan) {
	var gateEnv []string
	origins := make([]Origin, 0, len(input.Env))
	for _, set := range input.Env {
		gateEnv = mergeEnv(gateEnv, set.Env)
		origins = append(origins, Origin{Layer: set.Layer, Key: gatecfg.KeyGateEnv})
	}
	for idx, step := range plan {
		// A built-in runs this binary and a step with no command runs nothing.
		if len(gateEnv) == 0 || step.Source == SourceBuiltin || len(step.Run) == 0 {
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
