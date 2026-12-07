package complexity

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func magicSchema() pass.Schema[syntaxScope] {
	const paramExtraLanguages = "extra_languages"
	return pass.NewSchema(
		pass.Strings(
			paramAllowedNumbers, "number literals that are never magic", defaultAllowedNumbers(),
			func(cfg *syntaxScope, value []string) { cfg.allowed = value },
		),
		pass.Strings(
			paramExtraLanguages, "read by nothing; kept so an older config still loads", nil,
			func(*syntaxScope, []string) {},
		),
		pass.Strings(
			paramExemptAttributes, "markup attributes whose numbers are never magic",
			defaultExemptAttributes(),
			func(cfg *syntaxScope, value []string) { cfg.attributes = value },
		),
		pass.TestSupport(func(cfg *syntaxScope, value pass.Globs) { cfg.testSupport = value }),
	)
}
