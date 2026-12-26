package unusedexport

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	public      pass.Globs
	allow       []string
	testSupport pass.Globs
}

func schema() pass.Schema[settings] {
	const (
		paramPublic = "public"
		paramAllow  = "allow"
	)
	return pass.NewSchema(
		pass.GlobList(
			paramPublic,
			"globs of public API paths, used by another repository",
			[]string{"pkg/**", "**/pkg/**"},
			func(cfg *settings, value pass.Globs) { cfg.public = value },
		),
		pass.Strings(
			paramAllow,
			"names that may stay unused",
			nil,
			func(cfg *settings, value []string) { cfg.allow = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}
