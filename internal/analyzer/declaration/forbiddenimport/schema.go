package forbiddenimport

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	imports       []banlist.Entry
	allowOnly     []string
	isTestAllowed bool
	testSupport   pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Opaque(
			paramImports,
			"forbidden import paths and their subpaths, each a path or a {path, message, allow, files} map",
			"none",
			decodeImports,
			func(cfg *settings, value []banlist.Entry) { cfg.imports = value },
		).PerPath(),
		pass.Strings(
			paramAllowOnly,
			"when set, the only import paths allowed, with their subpaths; "+
				goStandardLibrary+" is the Go standard library",
			nil,
			func(cfg *settings, value []string) { cfg.allowOnly = value },
		).PerPath(),
		pass.Bool(
			paramAllowTests, "let test files import them", true,
			func(cfg *settings, value bool) { cfg.isTestAllowed = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}

func decodeImports(raw any) ([]banlist.Entry, string) {
	return banlist.Decode(raw, "path")
}
