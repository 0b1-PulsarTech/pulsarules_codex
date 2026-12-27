package governance

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func onlyChanged(hits []finding.Finding, lines *vcs.ChangedLines) []finding.Finding {
	if lines == nil {
		return hits
	}
	return slices.DeleteFunc(slices.Clone(hits), func(hit finding.Finding) bool {
		return !hit.IsBuildError && !lines.Keeps(hit.File, hit.Line)
	})
}

func keepReported(hits []finding.Finding, req Request) []finding.Finding {
	if !req.Reminders {
		hits = slices.DeleteFunc(slices.Clone(hits), func(hit finding.Finding) bool {
			return hit.Severity == finding.SeverityReminder
		})
	}
	return outsideModules(onlyChanged(hits, req.Lines), req.Modules)
}
