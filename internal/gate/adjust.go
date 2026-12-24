package gate

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func (input Input) adjust(plan Plan, changes gatecfg.Steps) {
	for _, change := range changes {
		for idx, step := range plan {
			if gatecfg.Names(change.ID, step.ID) {
				plan[idx] = input.adjusted(step, change)
			}
		}
	}
}

func (input Input) adjusted(step Step, change gatecfg.Step) Step {
	// A built-in builds its own command, so only its surroundings change.
	if step.Source == SourceBuiltin {
		change = gatecfg.Step{Env: change.Env, Timeout: change.Timeout, Layer: change.Layer}
	}
	step = step.withCommand(change).withSurroundings(change)
	isJudged := step.Status == StatusReady || step.Status == StatusUnavailable ||
		step.Status == StatusUnconfigured
	if len(change.Run) == 0 || !isJudged {
		return step
	}
	step.Reason = ""
	return input.checked(step)
}

func (step Step) withCommand(change gatecfg.Step) Step {
	if len(change.Run) > 0 {
		step.Run, step.argsAt = slices.Clone(change.Run), 0
		// The "nothing to run" exits belong to the replaced command; on another one they pass a failure.
		step.SkipExits, step.isReplaced = nil, true
		// What shaped the replaced command no longer shows in this one.
		step.Origin = slices.DeleteFunc(step.Origin, func(origin Origin) bool {
			return origin.Key == gatecfg.KeyRun || origin.Key == gatecfg.KeyArgs
		})
		step = step.creditedTo(change.Layer, gatecfg.KeyRun)
	}
	// A step with nothing to run takes no argument; its reason says why it has no command.
	if len(change.Args) > 0 && len(step.Run) > 0 {
		step = step.withArgs(change.Args).creditedTo(change.Layer, gatecfg.KeyArgs)
	}
	if len(change.Env) > 0 {
		step.Env = slices.Clone(mergeEnv(step.Env, change.Env))
		step = step.creditedTo(change.Layer, gatecfg.KeyEnv)
	}
	return step
}

func (step Step) withArgs(args []string) Step {
	at := cmp.Or(step.argsAt, len(step.Run))
	step.Run = slices.Insert(slices.Clone(step.Run), at, args...)
	if step.argsAt > 0 {
		step.argsAt += len(args)
	}
	return step
}

func release(plan Plan) {
	for idx, step := range plan {
		held := step.Run
		if step.isReplaced {
			// A replaced command is only read, so a flag inside a shell line counts.
			held = strings.Fields(strings.Join(step.Run, " "))
		}
		if at := lastNamed(step.Env, goFlagsName); at >= 0 {
			_, flags, _ := strings.Cut(step.Env[at], "=")
			held = slices.Concat(strings.Fields(flags), held)
		}
		missing := slices.DeleteFunc(slices.Clone(step.releaseArgs), func(wanted string) bool {
			return holdsFlag(held, wanted)
		})
		switch {
		case len(missing) == 0 || len(step.Run) == 0:
		case step.isReplaced:
			plan[idx].StageLacks = missing
		default:
			plan[idx] = step.withArgs(missing).creditedTo(gatecfg.LayerFlag, gatecfg.KeyStage)
			plan[idx].StageArgs = missing
		}
	}
}

func holdsFlag(args []string, wanted string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(arg, "-") && !strings.HasSuffix(arg, "=false") &&
			goFlagName(arg) == goFlagName(wanted)
	})
}

func (step Step) withSurroundings(change gatecfg.Step) Step {
	if change.Dir != "" {
		step.Dir = change.Dir
		step = step.creditedTo(change.Layer, gatecfg.KeyDir)
	}
	if change.Decoder != "" {
		step.Decoder = change.Decoder
		step = step.creditedTo(change.Layer, gatecfg.KeyDecoder)
	}
	if change.Timeout != "" {
		step.Timeout = stepTimeout(change.Timeout, step.Timeout)
		step = step.creditedTo(change.Layer, gatecfg.KeyTimeout)
	}
	if change.Optional {
		step.Optional = true
		step = step.creditedTo(change.Layer, gatecfg.KeyOptional)
	}
	return step
}

func (step Step) creditedTo(layer gatecfg.Layer, key gatecfg.Key) Step {
	step.Origin = append(step.Origin, Origin{Layer: layer, Key: key})
	return step
}
