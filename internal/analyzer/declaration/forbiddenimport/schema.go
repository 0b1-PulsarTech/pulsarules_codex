package forbiddenimport

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	imports       []banlist.Entry
	isTestAllowed bool
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Opaque(
			paramImports,
			"forbidden import paths and their subpaths, each a path or a {path, message, allow} map",
			"none",
			decodeImports,
			func(cfg *settings, value []banlist.Entry) { cfg.imports = value },
		),
		pass.Bool(
			paramAllowTests, "let test files import them", true,
			func(cfg *settings, value bool) { cfg.isTestAllowed = value },
		),
	)
}

func decodeImports(raw any) ([]banlist.Entry, string) {
	return banlist.Decode(raw, "path")
}
