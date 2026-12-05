package complexity

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func schema() pass.Schema[thresholds] {
	return pass.NewSchema(
		pass.Int(
			paramMaxComplexity, "cyclomatic complexity a function may reach",
			defaultMaxComplexity,
			func(cfg *thresholds, value int) { cfg.maxComplexity = value },
		).PerPath().LoosensWhenRaised(),
		pass.Int(
			paramMaxFuncLines, "lines a function may hold; a test gets 1.5 times",
			defaultMaxFuncLines,
			func(cfg *thresholds, value int) { cfg.maxFuncLines = value },
		).PerPath().LoosensWhenRaised(),
		pass.Int(
			paramMaxParams, "parameters a function may take", defaultMaxParams,
			func(cfg *thresholds, value int) { cfg.maxParams = value },
		).PerPath().LoosensWhenRaised(),
	)
}
