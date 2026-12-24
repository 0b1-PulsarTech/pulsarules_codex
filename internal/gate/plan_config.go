package gate

import (
	"cmp"
	"os/exec"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func declaredKinds(input Input) map[Kind]bool {
	kinds := make(map[Kind]bool, len(input.Steps))
	for _, declared := range input.Steps {
		kinds[Kind(declared.Kind)] = true
	}
	return kinds
}

func resolveKind(input Input, kind Kind) Plan {
	configured := configSteps(input, kind)
	rest := input
	rest.Roots = uncoveredRoots(input, kind, configured)
	isGoLeft := len(rest.Roots[language.Go]) > 0
	if len(input.Roots[language.Go]) > 0 && !isGoLeft {
		standForGo(configured, kind)
	}
	if len(configured) > 0 && len(rest.Roots) == 0 {
		return configured
	}
	if step, ok := runnerStep(input, kind); ok {
		target := Plan{step}
		if isGoLeft {
			standForGo(target, kind)
		}
		return append(configured, target...)
	}
	return append(configured, defaultSteps(rest, kind)...)
}

func uncoveredRoots(
	input Input, kind Kind, configured Plan,
) map[language.ID][]string {
	if len(configured) == 0 {
		return input.Roots
	}
	ids := make([]string, 0, len(configured))
	for _, step := range configured {
		ids = append(ids, step.ID)
	}
	defaultIDs := map[string]bool{}
	for _, entry := range profiles() {
		defaultIDs[string(entry.lang)+"-"+string(kind)] = true
	}
	if slices.ContainsFunc(ids, func(id string) bool { return !defaultIDs[id] }) {
		return nil
	}
	rest := map[language.ID][]string{}
	for lang, dirs := range input.Roots {
		if !slices.Contains(ids, string(lang)+"-"+string(kind)) {
			rest[lang] = dirs
		}
	}
	return rest
}

func configSteps(input Input, kind Kind) Plan {
	var plan Plan
	for _, declared := range input.Steps {
		if Kind(declared.Kind) == kind {
			plan = append(plan, input.configStep(declared, kind))
		}
	}
	return plan
}

func (input Input) configStep(declared gatecfg.Step, kind Kind) Step {
	step := Step{
		ID: declared.ID, Kind: kind, Source: SourceConfig,
		Dir: cmp.Or(declared.Dir, "."), Run: slices.Clone(declared.Run),
		Env: slices.Clone(declared.Env), Decoder: declared.Decoder,
		Optional: declared.Optional, Trust: declared.Trust,
		Timeout: stepTimeout(declared.Timeout, input.Settings.Timeout),
		Origin:  OriginsOf(nil, declared.Layer),
	}
	if !declared.Trust.IsRunnable() {
		step.Status = StatusUntrusted
		step.Reason = cmp.Or(declared.TrustFault, "command is pending trust")
		return step
	}
	return input.checked(step)
}

func stepTimeout(raw string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func (input Input) checked(step Step) Step {
	step.Status = StatusReady
	if len(step.Run) == 0 {
		step.Status, step.Reason = StatusUnconfigured, "step has no command"
		return step
	}
	hasTool := input.HasTool
	if hasTool == nil {
		hasTool = onPath
	}
	if !hasTool(step.Run[0]) {
		step.Status, step.Reason = StatusUnavailable, "tool missing: "+step.Run[0]
	}
	return step
}

func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
