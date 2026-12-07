package assertionposition

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	isEnabled   bool
	testSupport pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Bool(
			paramEnabled, "turn the rule on; it is off until a project asks", false,
			func(cfg *settings, value bool) { cfg.isEnabled = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}
