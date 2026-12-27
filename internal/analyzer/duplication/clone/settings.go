package clone

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	minPackages, minTestPackages, minStatements, minWords int
	allowed                                               []string
}

func schema() pass.Schema[settings] {
	const (
		defaultPackages     = 2
		defaultTestPackages = 3
		defaultWords        = 8
	)
	return pass.NewSchema(
		pass.Count(
			paramMinPackages, "packages a copied func must span; 0 is off", defaultPackages,
			func(cfg *settings, value int) { cfg.minPackages = value },
		).LoosensWhenRaised().ZeroDisables(),
		pass.Count(
			paramMinTestPackages, "test packages a copied test func must span; 0 is off",
			defaultTestPackages,
			func(cfg *settings, value int) { cfg.minTestPackages = value },
		).LoosensWhenRaised().ZeroDisables(),
		pass.Count(
			paramMinStatement, "statements a func needs to count as a copy", 0,
			func(cfg *settings, value int) { cfg.minStatements = value },
		).LoosensWhenRaised(),
		pass.Count(
			"min_words", "words a copied func needs to count as a copy", defaultWords,
			func(cfg *settings, value int) { cfg.minWords = value },
		).LoosensWhenRaised(),
		pass.Strings(
			"allow", "func names that may be copied across packages", nil,
			func(cfg *settings, value []string) { cfg.allowed = value },
		),
	).Across(func(cfg settings) string {
		if cfg.minPackages == 1 {
			return paramMinPackages + ": must be 0 or at least 2"
		}
		if cfg.minTestPackages == 1 {
			return paramMinTestPackages + ": must be 0 or at least 2"
		}
		return ""
	})
}

func (analyzer *Analyzer) settings(params pass.ParamSet) (settings, []finding.Finding) {
	cfg, problems := schema().Decode(params)
	found := make([]finding.Finding, 0, len(problems))
	for _, problem := range problems {
		found = append(found, analyzer.problem(problem))
	}
	return cfg, found
}

func (analyzer *Analyzer) problem(text string) finding.Finding {
	const configFile = ".pulsarules.yaml"
	found := analyzer.reporter.At(configFile, 0, text, "fix the param in "+configFile)
	found.Severity = finding.SeverityWarning
	return found
}
