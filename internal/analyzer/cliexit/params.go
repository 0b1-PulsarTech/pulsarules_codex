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
	allowed  map[int]bool
	paths    pass.Globs
	problems []string
}

func readSettings(params pass.ParamSet) settings {
	allowed, allowedProblems := readAllowed(params[paramAllowed])
	paths, problems := pass.ParamSet{
		paramPaths: params.Strings(paramPaths, []string{"cmd/**"}),
	}.Globs(paramPaths)
	return settings{allowed: allowed, paths: paths, problems: append(allowedProblems, problems...)}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "cli-commands", Params: []string{paramAllowed, paramPaths},
		Needs: syntax.CapCalls,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}
