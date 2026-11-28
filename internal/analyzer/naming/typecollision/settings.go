package typecollision

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func otherSites(found []site, self site) []string {
	var rows []string
	for _, item := range found {
		if item != self {
			rows = append(rows, fmt.Sprintf("%s:%d", item.file, item.line))
		}
	}
	slices.Sort(rows)
	return rows
}

func (analyzer *Analyzer) minPackages(params pass.ParamSet) (int, []finding.Finding) {
	const (
		defaultPackages = 3
		invalid         = -1
	)
	if _, set := params[paramMinPackages]; !set {
		return defaultPackages, nil
	}
	value := params.NonNegativeInt(paramMinPackages, invalid)
	if value != invalid && value != 1 {
		return value, nil
	}
	return 0, []finding.Finding{analyzer.reporter.At(
		".pulsarules.yaml", 0, ID+": min_packages must be 0 or at least 2",
		"fix the param in .pulsarules.yaml",
	)}
}
