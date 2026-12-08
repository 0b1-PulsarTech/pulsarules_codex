package overridereason

import (
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

const ID = "override-reason"

type DefaultSeverity func(analyzerID string) (finding.Severity, bool)

type Analyzer struct {
	reporter finding.Reporter
	defaults DefaultSeverity
}

func NewAnalyzer(defaults DefaultSeverity) *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatProject),
		defaults: defaults,
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Config == nil {
		return nil
	}
	var findings []finding.Finding
	for _, override := range ctx.Config.Overrides {
		// An open override is a preset or personal switch, not a path exclusion a file can explain.
		if override.Files.IsOpen() {
			continue
		}
		for _, id := range slices.Sorted(maps.Keys(override.Analyzers)) {
			rule := override.Analyzers[id]
			if strings.TrimSpace(rule.Reason) != "" || !analyzer.loosens(id, rule) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				projectfile.Name, 0, "the override of "+id+" loosens it and gives no reason",
				"add reason: <why> to the override entry",
			))
		}
	}
	return findings
}

func (analyzer *Analyzer) loosens(id string, rule pass.OverrideConfig) bool {
	if rule.Enabled != nil && !*rule.Enabled {
		return true
	}
	severity, named := finding.ParseSeverity(rule.Severity)
	if !named {
		return false
	}
	base, _, _ := strings.Cut(id, "/")
	floor, known := analyzer.defaults(base)
	return known && severity < floor
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "lint-config-change",
		Summary:  "an override that disables or lowers an analyzer for some paths with no reason",
		Severity: "warning",
	}
}
