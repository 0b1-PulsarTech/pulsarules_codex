package buildtag

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func schema() pass.Schema[gate] {
	return pass.NewSchema(
		pass.Strings(
			paramTags, "build tags the gate compiles; empty is off", nil,
			func(cfg *gate, value []string) { cfg.tags = value },
		),
		pass.Strings(
			paramExempt, "directories whose build tags are not compared", []string{"tools"},
			func(cfg *gate, value []string) { cfg.exempt = value },
		),
	)
}
