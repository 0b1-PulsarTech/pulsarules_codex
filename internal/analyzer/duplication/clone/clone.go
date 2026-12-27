package clone

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const (
	ID                   = "cross-package-clone"
	paramMinPackages     = "min_packages"
	paramMinTestPackages = "min_test_packages"
	paramMinStatement    = "min_statements"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatArch)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.ProjectDir == "" || ctx.Sources == nil {
		return nil
	}
	config, problems := analyzer.settings(ctx.Params(ID))
	if len(problems) > 0 {
		return problems
	}
	if config.minPackages == 0 {
		return nil
	}

	var findings []finding.Finding
	for _, group := range collect(ctx, config) {
		for _, found := range group.sites {
			findings = append(findings, analyzer.reporter.At(
				found.file, found.line,
				fmt.Sprintf("func %s is copied across packages", found.name),
				"move the helper into one shared home and import it; other sites: "+
					listSites(group.others(found)),
			))
		}
	}
	// A hook run is time-boxed by wall clock, so a partial scan there is noise, not a signal.
	if ctx.Origin == pass.OriginCLI && ctx.RepoUnitsPartial() {
		notice := analyzer.reporter.NewWithSuggestion(
			"clone check was partial: the repo-wide scan ran out of time, so only changed "+
				"files were compared outside Go",
			"run the check on a smaller scope, or rerun it with a warm cache",
		)
		notice.Severity = finding.SeverityInfo
		findings = append(findings, notice)
	}
	slices.SortFunc(findings, func(left, right finding.Finding) int {
		return cmp.Or(
			strings.Compare(left.File, right.File), cmp.Compare(left.Line, right.Line),
			strings.Compare(left.Message, right.Message),
		)
	})
	return findings
}

func listSites(others []string) string {
	const shown = 5
	if len(others) <= shown {
		return strings.Join(others, ", ")
	}
	return fmt.Sprintf("%s, and %d more", strings.Join(others[:shown], ", "), len(others)-shown)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "code-smells",
		Summary:  "a func copied across min_packages or more packages",
		Severity: "warning",
		Needs: syntax.CapFunctions | syntax.CapFingerprint | syntax.CapNames |
			syntax.CapImports | syntax.CapComments,
		Schema:    schema(),
		ReadsRepo: true,
	}
}
