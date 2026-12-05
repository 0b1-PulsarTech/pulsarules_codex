package clock

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
)

type waitSite struct {
	path    string
	line    int
	message string
	hint    string
	millis  float64
}

func rank(reporter finding.Reporter, sites []waitSite) []finding.Finding {
	const (
		errorSites  = 10
		errorMillis = duration.MsPerSecond
	)
	slices.SortStableFunc(sites, func(left, right waitSite) int {
		return cmp.Or(
			cmp.Compare(right.millis, left.millis),
			cmp.Compare(left.path, right.path),
			cmp.Compare(left.line, right.line),
		)
	})
	findings := make([]finding.Finding, 0, len(sites))
	for idx, site := range sites {
		hit := reporter.At(site.path, site.line, site.message, site.hint)
		hit.Severity = finding.SeverityWarning
		if idx < errorSites && site.millis >= errorMillis {
			hit.Severity = finding.SeverityError
		}
		findings = append(findings, hit)
	}
	return findings
}

func costLabel(millis float64) string {
	if millis >= duration.MsPerSecond {
		return fmt.Sprintf("%.1f s", millis/duration.MsPerSecond)
	}
	return fmt.Sprintf("%.0f ms", millis)
}

func directMessage(label string, millis float64) string {
	if millis <= 0 {
		return label
	}
	return label + ", ~" + costLabel(millis)
}

func wrapperMessage(wrap wrapper, spent usage) string {
	calls := fmt.Sprintf("%d calls", spent.calls)
	if spent.calls == 1 {
		calls = "1 call"
	}
	text := fmt.Sprintf("%s is a wait wrapper with %s", wrap.name, calls)
	if spent.millis <= 0 {
		return text
	}
	return text + ", ~" + costLabel(spent.millis) + " in total"
}
