package character

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	extensions []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Extensions(
			markedExtensions(), "every source extension and .md",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
