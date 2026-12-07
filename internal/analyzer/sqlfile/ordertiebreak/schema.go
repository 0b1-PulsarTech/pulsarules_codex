package ordertiebreak

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	paths   pass.Globs
	unique  pass.Globs
	timeCol pass.Globs
	batch   pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			paramPaths, "globs of the sqlc query files that are judged",
			[]string{"**/*.sql"},
			func(cfg *settings, value pass.Globs) { cfg.paths = value },
		),
		pass.GlobList(
			paramUnique, "column names that are unique, so an ORDER BY ending in one is stable",
			[]string{"id"},
			func(cfg *settings, value pass.Globs) { cfg.unique = value },
		),
		pass.GlobList(
			paramTimeCol, "column names that are time-like and so tie often",
			[]string{
				"*_at", "*_on", "*_time", "*_date", "*_timestamp",
				"created", "updated", "date", "time", "timestamp", "ts",
			},
			func(cfg *settings, value pass.Globs) { cfg.timeCol = value },
		),
		pass.GlobList(
			paramBatch, "query name globs of worker batches, which are judged by no order",
			[]string{"Claim*", "Delete*", "Mark*", "ListDue*", "ListStale*", "ListExpired*"},
			func(cfg *settings, value pass.Globs) { cfg.batch = value },
		),
	)
}
