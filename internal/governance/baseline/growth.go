package baseline

import (
	"cmp"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func (old claim) measures(hit finding.Finding) bool {
	return old.hit.Size.Of == hit.Size.Of && old.entry.Analyzer == hit.AnalyzerID &&
		cmp.Or(old.hit.Size.In, old.entry.File) == cmp.Or(hit.Size.In, hit.File)
}

func added(hit finding.Finding) finding.Finding {
	// A project that lowered the check to info keeps it there.
	if hit.Size.Of != "" && !hit.Size.IsAdvisory && hit.Severity == finding.SeverityWarning {
		hit.Severity = finding.SeverityError
	}
	return hit
}

func grown(old, hit finding.Finding) finding.Finding {
	hit.Message = fmt.Sprintf("%s; it was %d at the merge base", hit.Message, old.Size.Value)
	// Past a hard cap the old size was still under, the finding keeps the severity of the cap.
	if hit.Severity <= old.Severity {
		hit.Severity = min(hit.Severity, finding.SeverityWarning)
	}
	return hit
}
