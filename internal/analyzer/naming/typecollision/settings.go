package typecollision

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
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

func (analyzer *Analyzer) refusedMinPackages(problems []string) []finding.Finding {
	for _, problem := range problems {
		if strings.HasPrefix(problem, paramMinPackages+":") {
			return []finding.Finding{analyzer.reporter.At(
				".pulsarules.yaml", 0, ID+": min_packages must be 0 or at least 2",
				"fix the param in .pulsarules.yaml",
			)}
		}
	}
	return nil
}
