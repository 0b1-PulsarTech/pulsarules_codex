package migrationdml

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	paths pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			paramPaths, "globs of the migration files that are judged",
			[]string{"**/migrations/**/*.sql"},
			func(cfg *settings, value pass.Globs) { cfg.paths = value },
		),
	)
}
