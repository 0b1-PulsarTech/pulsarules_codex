package messageshape

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	properNames []string
	testSupport pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			paramProperNames, "proper names that may start an error message", nil,
			func(cfg *settings, value []string) { cfg.properNames = value },
		).PerPath(),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}
