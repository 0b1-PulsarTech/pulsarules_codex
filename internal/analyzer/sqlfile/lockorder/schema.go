package lockorder

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	paths  pass.Globs
	unique pass.Globs
}

func schema() pass.Schema[settings] {
	const paramPaths = "paths"
	return pass.NewSchema(
		pass.GlobList(
			paramPaths, "globs of the sqlc query files that are judged",
			[]string{"**/*.sql"},
			func(cfg *settings, value pass.Globs) { cfg.paths = value },
		),
		pass.GlobList(
			paramUnique, "column names that are unique, so a lock keyed or ordered by one is safe",
			[]string{"id"},
			func(cfg *settings, value pass.Globs) { cfg.unique = value },
		),
	)
}
