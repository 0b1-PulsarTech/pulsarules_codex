package foreignsource

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	forbidden []string
	allow     pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			ParamForbidden, "languages whose source files must not be tracked; empty is off", nil,
			func(cfg *settings, value []string) { cfg.forbidden = value },
		),
		pass.GlobList(
			ParamAllow, "globs of tracked files that are accepted", nil,
			func(cfg *settings, value pass.Globs) { cfg.allow = value },
		),
	)
}
