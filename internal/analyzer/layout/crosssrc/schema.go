package crosssrc

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	packages   []string
	extensions []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			paramPackages, "workspace package roots whose internals stay private", nil,
			func(cfg *settings, value []string) { cfg.packages = value },
		),
		pass.Extensions(
			defaultExtensions(), ".dart,.ts,.tsx,.mts,.js,.jsx,.mjs,.svelte,.py",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
