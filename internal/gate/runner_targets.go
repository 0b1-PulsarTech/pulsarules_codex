package gate

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func runnerStep(input Input, kind Kind) (Step, bool) {
	runner := input.Settings.Runner
	if runner == "" {
		return Step{}, false
	}
	target := input.Targets[string(kind)]
	if target == "" && slices.Contains(input.Declared, string(kind)) {
		target = string(kind)
	}
	if target == "" {
		return Step{}, false
	}
	step := Step{
		ID: string(kind), Kind: kind, Source: SourceRunner, Dir: ".",
		Run:     []string{runner, target},
		Timeout: input.Settings.Timeout,
		Origin:  OriginsOf(input.Layers, "", gatecfg.KeyRunner, gatecfg.TargetKey(string(kind))),
	}
	return input.checked(step), true
}
