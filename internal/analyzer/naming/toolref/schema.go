package toolref

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	terms  []string
	exempt pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			ParamTerms, "tool names no file may reference; empty is off", nil,
			func(cfg *settings, value []string) { cfg.terms = value },
		),
		pass.GlobList(
			ParamExempt, "globs of files that may name the tool", nil,
			func(cfg *settings, value pass.Globs) { cfg.exempt = value },
		),
	)
}
