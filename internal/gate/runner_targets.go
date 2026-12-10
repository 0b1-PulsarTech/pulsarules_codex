package gate

import "slices"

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
	}
	return input.checked(step), true
}
