package singleletter

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Bool(
			paramExportedOnly, "judge exported names only", false,
			func(cfg *settings, value bool) { cfg.exportedOnly = value },
		),
		pass.Opaque(
			paramAllowedNames, "single letters that stay allowed; non-text entries are skipped",
			"none", skipNonText,
			func(cfg *settings, value []string) { cfg.allowed = value },
		),
	)
}

func skipNonText(raw any) (names []string, problem string) {
	return pass.ParamSet{paramAllowedNames: raw}.Strings(paramAllowedNames, nil), ""
}
