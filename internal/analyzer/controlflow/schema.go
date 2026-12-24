package controlflow

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	isElseForbidden bool
	minIfComplexity int
}

func schema() pass.Schema[settings] {
	const defaultMinIfComplexity = 4
	return pass.NewSchema(
		pass.Bool(
			paramForbidElse, "flag every else, not only the one after a returning branch", false,
			func(cfg *settings, value bool) { cfg.isElseForbidden = value },
		),
		pass.Int(
			paramMinIfComplexity,
			"weight of a nest of ifs that is reported: an inner if costs its if depth, an else one",
			defaultMinIfComplexity,
			func(cfg *settings, value int) { cfg.minIfComplexity = value },
		).PerPath().LoosensWhenRaised(),
	)
}
