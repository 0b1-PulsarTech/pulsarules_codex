package assertionposition

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	isEnabled bool
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Bool(
			paramEnabled, "turn the rule on; it is off until a project asks", false,
			func(cfg *settings, value bool) { cfg.isEnabled = value },
		),
	)
}
