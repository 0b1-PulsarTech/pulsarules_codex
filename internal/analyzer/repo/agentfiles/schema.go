package agentfiles

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	extra pass.Globs
	allow pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			ParamPaths, "extra globs of agent tooling files that must not be tracked", nil,
			func(cfg *settings, value pass.Globs) { cfg.extra = value },
		),
		pass.GlobList(
			ParamAllow, "globs of tracked agent files that are accepted", nil,
			func(cfg *settings, value pass.Globs) { cfg.allow = value },
		),
	)
}
