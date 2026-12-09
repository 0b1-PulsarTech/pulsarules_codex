package tablefile

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	paths, exclude pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			paramPaths, "globs of the schema files that must create one table each",
			[]string{"**/schema/**/*.sql", "**/schemas/**/*.sql", "**/schema.sql"},
			func(cfg *settings, value pass.Globs) { cfg.paths = value },
		),
		pass.GlobList(
			paramExclude, "globs left out of paths; a migration may create several tables",
			[]string{"**/migrations/**"},
			func(cfg *settings, value pass.Globs) { cfg.exclude = value },
		),
	)
}
