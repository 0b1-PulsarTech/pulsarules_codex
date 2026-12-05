package forbiddenimport

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	imports       []string
	isTestAllowed bool
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			paramImports, "import paths and their subpaths that are forbidden; empty is off", nil,
			func(cfg *settings, value []string) { cfg.imports = value },
		),
		pass.Bool(
			paramAllowTests, "let test files import them", true,
			func(cfg *settings, value bool) { cfg.isTestAllowed = value },
		),
	)
}
