package sdkimport

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	testSupport, adapters pass.Globs
	modules, wiring       []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			"modules", "metrics, tracing and error-reporting SDK roots, with their subpaths",
			defaultModules(), func(cfg *settings, value []string) { cfg.modules = value },
		).PerPath(),
		pass.Strings(
			"wiring", "SDK paths that expose or wire instrumentation and emit nothing by hand",
			defaultWiring(), func(cfg *settings, value []string) { cfg.wiring = value },
		).PerPath(),
		pass.GlobList(
			"adapters",
			"globs, lowercase, of the adapter and of the code that builds it at startup",
			defaultAdapters(),
			func(cfg *settings, value pass.Globs) { cfg.adapters = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}
