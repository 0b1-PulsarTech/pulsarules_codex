package clone

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	minPackages   int
	minStatements int
	allowed       []string
}

func (analyzer *Analyzer) settings(params pass.ParamSet) (settings, []finding.Finding) {
	const (
		defaultPackages   = 3
		defaultStatements = 4
		invalid           = -1
	)
	found := settings{
		minPackages:   defaultPackages,
		minStatements: defaultStatements,
		allowed:       params.Strings(paramAllow, nil),
	}
	var problems []finding.Finding
	if _, set := params[paramMinPackages]; set {
		found.minPackages = params.NonNegativeInt(paramMinPackages, invalid)
		if found.minPackages == invalid || found.minPackages == 1 {
			problems = append(problems, analyzer.problem("min_packages must be 0 or at least 2"))
		}
	}
	if _, set := params[paramMinStatement]; set {
		found.minStatements = params.Int(paramMinStatement, invalid)
		if found.minStatements == invalid {
			problems = append(problems, analyzer.problem("min_statements must be at least 1"))
		}
	}
	return found, problems
}

func (analyzer *Analyzer) problem(text string) finding.Finding {
	const configFile = ".pulsarules.yaml"
	found := analyzer.reporter.At(configFile, 0, text, "fix the param in "+configFile)
	found.Severity = finding.SeverityWarning
	return found
}
