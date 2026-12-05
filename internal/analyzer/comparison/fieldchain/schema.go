package fieldchain

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	minFields int
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Int(
			paramMinFields, "fields compared one by one before the chain is flagged",
			defaultMinFields,
			func(cfg *settings, value int) { cfg.minFields = value },
		).PerPath().LoosensWhenRaised(),
	)
}
