package gate

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func builtinSteps(input Input) Plan {
	settings := input.Settings
	plan := Plan{
		input.governanceStep(),
		newBuiltin(input, "history", KindHistory, map[string]string{
			"scope": "history", "range": input.Range, "fail_on": settings.FailOn,
		}, gatecfg.KeyFailOn, gatecfg.KeyRequireTools, input.rangeKey()),
	}
	if settings.Validate == "on" || settings.Validate == "auto" && input.HasOverlay {
		plan = append(plan, newBuiltin(
			input, "validate", KindValidate, map[string]string{"overlay": "true"},
			gatecfg.KeyValidate,
		))
	}
	if settings.Leak != "off" {
		plan = append(plan, newBuiltin(input, "leak", KindLeak, map[string]string{
			"analyzer": "history-leak", "range": input.Range,
			"require_scanned": boolOption(settings.Leak == "required"),
		}, gatecfg.KeyLeak, input.rangeKey()))
	}
	return plan
}

func (input Input) governanceStep() Step {
	options := map[string]string{
		"scope": string(ScopeFull), "all_files": "true", "fail_on": input.Settings.FailOn,
		"require_tools": boolOption(input.Settings.RequireTools),
	}
	keys := []gatecfg.Key{gatecfg.KeyFailOn, gatecfg.KeyRequireTools, gatecfg.KeyScope}
	switch {
	case input.Stage == StageRelease:
		keys = append(keys, gatecfg.KeyStage)
	case input.Scope == ScopeChanged:
		options["scope"], options["base"] = string(ScopeChanged), input.rangeStart()
		options["new_findings"] = "true"
		delete(options, "all_files")
		keys = append(keys, input.rangeKey())
	}
	if len(input.Delegated) > 0 {
		options["delegated"] = strings.Join(slices.Sorted(slices.Values(input.Delegated)), ",")
	}
	return newBuiltin(input, "governance", KindGovernance, options, keys...)
}

func (input Input) rangeStart() string {
	start, _, isSpan := strings.Cut(input.Range, "..")
	if isSpan && start != "" {
		return start
	}
	return input.Settings.Target
}

func boolOption(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func newBuiltin(
	input Input, id string, kind Kind, options map[string]string, keys ...gatecfg.Key,
) Step {
	return Step{
		ID: id, Kind: kind, Source: SourceBuiltin, Dir: ".", Status: StatusReady,
		Timeout: input.Settings.Timeout, Options: options,
		Origin: OriginsOf(input.Layers, gatecfg.LayerProfile, keys...),
	}
}
