package strayoutput

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type settings struct {
	testSupport pass.Globs
	outputPaths pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.GlobList(
			"output_paths", "globs of command, script and end-to-end code whose job is output",
			[]string{"**/e2e/**", "**/scripts/**", "**/cli/**", "**/cmd/**"},
			func(cfg *settings, value pass.Globs) { cfg.outputPaths = value },
		),
	)
}

func (cfg settings) isExempt(fc pass.FileChange, file *syntax.File) bool {
	return fc.Generated || file.Entry || fc.WithTestSupport(cfg.testSupport).IsTest ||
		cfg.outputPaths.Match(filepath.ToSlash(fc.Path))
}
