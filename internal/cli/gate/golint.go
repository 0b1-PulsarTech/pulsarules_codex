package gate

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
)

func goLint(
	file *projectfile.File, selection golangcilint.Selection, root string,
) (gateplan.GoLint, error) {
	cfg, err := loader.Build(file, "")
	if err != nil {
		return gateplan.GoLint{}, fmt.Errorf("build the governance config: %w", err)
	}
	analyzer := golangcilint.NewAnalyzer(golangcilint.ID, selection)
	lint := chosenLinter(analyzer, root, cfg.Analyzers[golangcilint.ID].Params)
	if isCoveredByGovernance(file, cfg) {
		lint.CoveredBy = "governance (" + golangcilint.ID + ")"
		lint.Covered = governanceLintDirs(root)
	}
	return lint, nil
}

func governanceLintDirs(root string) []string {
	// The golangci-lint analyzer runs in the go.work uses, else in the root module alone.
	if uses := goWorkUses(root); len(uses) > 0 {
		return uses
	}
	return []string{"."}
}

func chosenLinter(
	analyzer *golangcilint.Analyzer, root string, params map[string]any,
) gateplan.GoLint {
	argv, err := analyzer.Command(root, params)
	if err != nil {
		return gateplan.GoLint{Fault: err.Error()}
	}
	return gateplan.GoLint{Run: argv}
}

func isCoveredByGovernance(file *projectfile.File, cfg *config.GovernanceConfig) bool {
	hasOwnGovernance := false
	for _, step := range file.Gate.Steps {
		hasOwnGovernance = hasOwnGovernance || gateplan.Kind(step.Kind) == gateplan.KindGovernance
	}
	return !hasOwnGovernance && cfg.Enabled(golangcilint.ID) &&
		!slices.Contains(file.PersonalOff, golangcilint.ID)
}
