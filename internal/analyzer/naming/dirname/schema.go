package dirname

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	include pass.Globs
	exempt  pass.Globs
	pattern string
}

func schema() pass.Schema[settings] {
	const defaultPattern = `^[a-z][a-z0-9]*$`
	return pass.NewSchema(
		pass.GlobList(
			paramInclude, "globs of files whose directories are judged; empty is off", nil,
			func(cfg *settings, value pass.Globs) { cfg.include = value },
		),
		pass.GlobList(
			paramExempt, "globs of directories that may break the pattern", nil,
			func(cfg *settings, value pass.Globs) { cfg.exempt = value },
		),
		pass.Text(
			paramPattern, "regular expression a directory name must match", defaultPattern,
			func(cfg *settings, value string) { cfg.pattern = value },
		),
	)
}
