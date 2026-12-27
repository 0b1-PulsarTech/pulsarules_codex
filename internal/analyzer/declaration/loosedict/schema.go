package loosedict

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/typeescape"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	testSupport pass.Globs
	boundary    pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.GlobList(
			"boundary_paths", "globs of transport and adapter code that reads the raw shape",
			append(typeescape.BoundaryPaths(), "**/routes/**"),
			func(cfg *settings, value pass.Globs) { cfg.boundary = value },
		),
	)
}
