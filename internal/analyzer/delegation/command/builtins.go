package command

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type builtinScope string

const (
	scopeRoot builtinScope = "root"
	scopeDir  builtinScope = "dir"
)

type builtin struct {
	id         string
	lang       language.ID
	format     string
	run        []string
	scope      builtinScope
	marker     string
	skipSvelte bool
}

func builtins() []builtin {
	return []builtin{
		{
			id: "ruff", lang: language.Python, format: "ruff-check-json",
			run:   []string{"ruff", "check", "--output-format=json", "."},
			scope: scopeRoot,
		},
		{
			id: "tsgo", lang: language.TypeScript, format: "tsc-text",
			run:   []string{"tsgo", "--noEmit", "--pretty", "false"},
			scope: scopeDir, marker: "tsconfig.json", skipSvelte: true,
		},
	}
}
