package resultcount

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	maxResults int
}

func schema() pass.Schema[settings] {
	const defaultMaxResults = 3
	return pass.NewSchema(
		pass.Int(
			paramMaxResults, "results a function may return", defaultMaxResults,
			func(cfg *settings, value int) { cfg.maxResults = value },
		).LoosensWhenRaised(),
	)
}
