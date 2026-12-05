package bodyheader

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	minLines int
}

func schema() pass.Schema[settings] {
	const defaultMinLines = 2
	return pass.NewSchema(
		pass.Int(
			paramMinLines, "prose lines that make a comment block a body header", defaultMinLines,
			func(cfg *settings, value int) { cfg.minLines = value },
		).LoosensWhenRaised(),
	)
}
