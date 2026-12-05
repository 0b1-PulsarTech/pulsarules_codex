package filecount

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	maxFiles   int
	exempt     []string
	extensions []string
}

func schema() pass.Schema[settings] {
	const defaultMaxFiles = 10
	return pass.NewSchema(
		pass.Int(
			paramMaxFiles, "non-test source files a package directory may hold", defaultMaxFiles,
			func(cfg *settings, value int) { cfg.maxFiles = value },
		).LoosensWhenRaised(),
		pass.Strings(
			paramExempt, "package directory patterns left out of the count", nil,
			func(cfg *settings, value []string) { cfg.exempt = value },
		),
		pass.Extensions(
			defaultExtensions(), "every Go, Dart, Python, TS, JS and Svelte extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
