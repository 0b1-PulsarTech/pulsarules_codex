package topdirs

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	allowed []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			ParamAllowed, "top-level directory names; none keeps the analyzer idle", nil,
			func(cfg *settings, value []string) { cfg.allowed = value },
		),
	)
}
