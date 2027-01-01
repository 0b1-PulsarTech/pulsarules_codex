package portlock

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	testSupport pass.Globs
	ports       []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.Strings(
			"ports",
			"last word of a name in the receiver that holds an instrumentation port, lowercase",
			[]string{
				"monitor",
				"observer",
				"tracer",
				"metric",
				"metrics",
				"telemetry",
				"instrumentation",
			},
			func(cfg *settings, value []string) { cfg.ports = value },
		),
	)
}
