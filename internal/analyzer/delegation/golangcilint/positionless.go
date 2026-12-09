package golangcilint

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func positionless(issue lintIssue) finding.Finding {
	severity := finding.SeverityWarning
	if strings.Contains(issue.Severity, "error") {
		severity = finding.SeverityError
	}
	return finding.Finding{
		AnalyzerID: fmt.Sprintf("golangci-lint/%s", issue.FromLinter),
		Tool:       "golangci-lint",
		Severity:   severity,
		Category:   finding.CatSyntax,
		Message:    "no position (package load failure?): " + namedPackage(issue.Text),
	}
}

func namedPackage(text string) string {
	header, rest, hasBody := strings.Cut(text, "\n")
	pkg, isHeader := strings.CutPrefix(header, "# ")
	if isHeader && hasBody && !strings.ContainsAny(pkg, " \t") {
		return pkg + ": " + rest
	}
	return text
}
