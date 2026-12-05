package siblingreplace

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	ignore []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			paramIgnore, "module paths that may import a sibling without a replace", nil,
			func(cfg *settings, value []string) { cfg.ignore = value },
		),
	)
}
