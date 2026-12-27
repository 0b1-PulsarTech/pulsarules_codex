package typeescape

import (
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	testSupport pass.Globs
	boundary    pass.Globs
	fixtures    pass.Globs
	checks      []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.GlobList(
			"boundary_paths",
			"globs of transport and adapter code where a raw value is narrowed once",
			BoundaryPaths(),
			func(cfg *settings, value pass.Globs) { cfg.boundary = value },
		),
		pass.GlobList(
			"fixture_paths", "globs of seed and fixture builders that hand rows to a bulk insert",
			[]string{"**/seed/**", "**/dbseed/**", "**/devseed/**"},
			func(cfg *settings, value pass.Globs) { cfg.fixtures = value },
		),
		pass.Strings(
			"checks", "checks to run: cast (as, cast) and opt-in untyped (any, Any, dynamic)",
			[]string{"cast"},
			func(cfg *settings, value []string) { cfg.checks = value },
		),
	)
}

func BoundaryPaths() []string {
	return []string{
		"**/transport/**", "**/infra/**", "**/interop/**", "**/adapter/**",
		"**/adapters/**", "**/http/**", "**/rest/**", "**/server/**", "**/wire/**",
		"**/client/**", "**/*_wire.*", "**/*.server.*", "**/+server.*",
		"**/grpcport/**", "**/httpport/**", "**/restport/**",
	}
}

func (cfg settings) isBoundary(path string) bool {
	slashed := filepath.ToSlash(path)
	return cfg.boundary.Match(slashed) || cfg.fixtures.Match(slashed)
}

func (cfg settings) runs(check string) bool { return slices.Contains(cfg.checks, check) }
