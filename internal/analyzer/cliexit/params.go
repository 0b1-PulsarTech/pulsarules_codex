package cliexit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	paramAllowed = "allowed"
	paramPaths   = "paths"
)

type settings struct {
	allowed     map[int]bool
	paths       pass.Globs
	testSupport pass.Globs
	problems    []string
}

func readSettings(params pass.ParamSet) settings {
	cfg, problems := schema().Decode(params)
	if cfg.allowed == nil {
		cfg.allowed = map[int]bool{0: true, 1: true, 2: true}
	}
	cfg.problems = problems
	return cfg
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "cli-commands",
		Summary:  "a command that exits with a code outside the allowed list",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapCalls,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}
