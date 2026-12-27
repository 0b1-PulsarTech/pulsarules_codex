package swallowed

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct{ testSupport pass.Globs }

func schema() pass.Schema[settings] {
	return pass.NewSchema(pass.GlobList(
		pass.ParamTestSupport, "globs of test-support code judged like test files",
		// Only here: other analyzers judge Go, where a package named e2e can be production code.
		append(pass.DefaultTestSupportGlobs(), "**/e2e/**"),
		func(cfg *settings, value pass.Globs) { cfg.testSupport = value },
	))
}
