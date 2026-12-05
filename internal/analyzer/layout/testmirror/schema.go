package testmirror

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	exempt     pass.Globs
	extensions []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			paramExempt, "source path globs that need no mirrored test", nil,
			func(cfg *settings, value pass.Globs) { cfg.exempt = value },
		),
		pass.Extensions(
			[]string{".dart"}, ".dart",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
