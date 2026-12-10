package gate

import (
	"slices"
	"strings"
)

func builtinSteps(input Input) Plan {
	settings := input.Settings
	governance := map[string]string{
		"scope": "full", "all_files": "true", "fail_on": settings.FailOn,
		"require_tools": boolOption(settings.RequireTools),
	}
	if len(input.Delegated) > 0 {
		governance["delegated"] = strings.Join(slices.Sorted(slices.Values(input.Delegated)), ",")
	}
	plan := Plan{
		newBuiltin(input, "governance", KindGovernance, governance),
		newBuiltin(input, "history", KindHistory, map[string]string{
			"scope": "history", "range": input.Range, "fail_on": settings.FailOn,
		}),
	}
	if settings.Validate == "on" || settings.Validate == "auto" && input.HasOverlay {
		plan = append(
			plan,
			newBuiltin(input, "validate", KindValidate, map[string]string{"overlay": "true"}),
		)
	}
	if settings.Leak != "off" {
		plan = append(plan, newBuiltin(input, "leak", KindLeak, map[string]string{
			"analyzer": "history-leak", "range": input.Range,
			"require_scanned": boolOption(settings.Leak == "required"),
		}))
	}
	return plan
}

func boolOption(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func newBuiltin(input Input, id string, kind Kind, options map[string]string) Step {
	return Step{
		ID: id, Kind: kind, Source: SourceBuiltin, Dir: ".", Status: StatusReady,
		Timeout: input.Settings.Timeout, Options: options,
	}
}
