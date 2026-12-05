package filerole

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	roles    []string
	minFiles int
}

func schema() pass.Schema[settings] {
	const defaultMinFiles = 2
	return pass.NewSchema(
		pass.Strings(
			paramRoles, "file roles to enforce: ports, errors, models", nil,
			func(cfg *settings, value []string) { cfg.roles = value },
		),
		pass.Int(
			paramMinFiles, "non-test Go files a package needs before roles apply", defaultMinFiles,
			func(cfg *settings, value int) { cfg.minFiles = value },
		).LoosensWhenRaised(),
	)
}
