package gate

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func goLint(
	file *projectfile.File, selection golangcilint.Selection, repo discovery.Lister,
) (gateplan.GoLint, error) {
	cfg, err := loader.Build(file, "")
	if err != nil {
		return gateplan.GoLint{}, fmt.Errorf("build the governance config: %w", err)
	}
	analyzer := golangcilint.NewAnalyzer(golangcilint.ID, selection)
	lint := chosenLinter(analyzer, repo.Root(), cfg.Analyzers[golangcilint.ID].Params)
	if isCoveredByGovernance(file, cfg) {
		lint.CoveredBy = "governance (" + golangcilint.ID + ")"
		lint.Covered = governanceLintDirs(repo, cfg.SkipDirs)
	}
	return lint, nil
}

func governanceLintDirs(repo discovery.Lister, skipDirs []string) []string {
	// The listing the governance step reads, so both count the same modules.
	walkSkips, gitSkips := projectfacts.SkipSets(skipDirs)
	sources, _ := discovery.Listed(repo, walkSkips, gitSkips, slog.Default())
	return golangcilint.LintedDirs(repo.Root(), sources)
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
