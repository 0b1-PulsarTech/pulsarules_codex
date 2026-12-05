package simplification

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	extensions []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Extensions(
			language.SourceExtensions(), "every source extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
