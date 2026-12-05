package controlflow

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	isElseForbidden bool
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Bool(
			paramForbidElse, "flag every else, not only the one after a returning branch", false,
			func(cfg *settings, value bool) { cfg.isElseForbidden = value },
		),
	)
}
