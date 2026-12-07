package cliexit

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Opaque(
			paramAllowed, "exit codes a command may pass; a list, an integer or comma text",
			"0,1,2", decodeAllowed,
			func(cfg *settings, value map[int]bool) { cfg.allowed = value },
		),
		pass.GlobList(
			paramPaths, "globs of the files whose exit calls are judged", []string{"cmd/**"},
			func(cfg *settings, value pass.Globs) { cfg.paths = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}

func decodeAllowed(raw any) (map[int]bool, string) {
	codes, problems := readAllowed(raw)
	return codes, strings.Join(problems, "; ")
}
