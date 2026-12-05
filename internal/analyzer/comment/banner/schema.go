package banner

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	extensions []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Extensions(
			defaultExtensions(), "every extension with a comment syntax",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
