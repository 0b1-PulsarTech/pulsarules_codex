package golangcilint

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

const maxMessageBytes = 2048

func unavailable(stderr string) bool {
	const lockContention = "parallel golangci-lint is running"
	// Blocking the gate on lock contention fails a commit for something outside
	// the author's code, which is how a gate stops being run at all.
	return strings.Contains(stderr, lockContention)
}

func cutShort(outcome command.Outcome, code int) bool {
	const killedBySignal = -1
	return outcome == command.TimedOut || (outcome == command.Exited && code == killedBySignal)
}

func waitedForLock(result process.Result) bool {
	// A wait for the lock that is cut short prints nothing, so silence counts as busy.
	if strings.TrimSpace(result.Stdout) != "" {
		return false
	}
	return strings.TrimSpace(result.Stderr) == "" || unavailable(result.Stderr)
}

type lintReport struct {
	Issues []lintIssue `json:"Issues"`
}

type lintIssue struct {
	FromLinter string  `json:"FromLinter"`
	Text       string  `json:"Text"`
	Severity   string  `json:"Severity"`
	Pos        lintPos `json:"Pos"`
}

type lintPos struct {
	Filename string `json:"Filename"`
	Line     int    `json:"Line"`
}

func (analyzer *Analyzer) parseOutput(
	result process.Result, cmdErr error, roots lintRoots,
) []finding.Finding {
	if failure := analyzer.exitFailure(result, cmdErr); failure != nil {
		return failure
	}

	var parsed lintReport
	jsonOutput := extractJSON([]byte(result.Stdout))
	if analyzer.runner == "vxc" {
		issues, parseErr := parseVXCissues(extractArray([]byte(result.Stdout)))
		if parseErr != nil {
			return []finding.Finding{analyzer.failure.New(
				fmt.Sprintf("failed to parse vxc output: %s", parseErr),
			)}
		}
		return analyzer.issueFindings(issues, roots)
	}
	if parseErr := json.Unmarshal(jsonOutput, &parsed); parseErr != nil {
		return []finding.Finding{
			analyzer.failure.New(
				fmt.Sprintf("failed to parse golangci-lint output: %s", parseErr),
			),
		}
	}

	return analyzer.issueFindings(parsed.Issues, roots)
}

func (analyzer *Analyzer) exitFailure(result process.Result, cmdErr error) []finding.Finding {
	outcome, _ := command.Classify(cmdErr, lintExitCodes())
	if outcome == command.Completed || outcome == command.Reported {
		return nil
	}
	if isBusy(result, cmdErr) {
		return []finding.Finding{analyzer.warning.New(
			"golangci-lint was busy elsewhere; its checks did not run",
		)}
	}
	switch outcome {
	case command.TimedOut, command.Exited:
		return []finding.Finding{analyzer.failed("golangci-lint failed", result.Stderr)}
	case command.OutputExceeded:
		reason := fmt.Sprintf(
			"golangci-lint failed: output exceeded %d bytes", command.MaxOutputBytes,
		)
		return []finding.Finding{analyzer.failed(reason, result.Stderr)}
	}
	// Otherwise the command never produced stdout to parse; report the real
	// cause, not a JSON parse failure on empty output.
	return []finding.Finding{analyzer.failure.New(
		"golangci-lint failed: " + printable.Head(cmdErr.Error(), maxMessageBytes),
	)}
}

func (analyzer *Analyzer) failed(reason, stderr string) finding.Finding {
	if detail := printable.Tail(stderr, maxMessageBytes); detail != "" {
		reason += ": " + detail
	}
	return analyzer.failure.New(reason)
}

func (analyzer *Analyzer) issueFindings(
	issues []lintIssue, roots lintRoots,
) []finding.Finding {
	var findings []finding.Finding
	for _, issue := range issues {
		if issue.Pos.Filename == "" {
			findings = append(findings, positionless(issue))
			continue
		}
		name, inside := roots.place(issue.Pos.Filename)
		if !inside {
			findings = append(findings, analyzer.escapedFinding(issue))
			continue
		}
		severity := finding.SeverityWarning
		if strings.Contains(issue.Severity, "error") {
			severity = finding.SeverityError
		}
		findings = append(findings, finding.Finding{
			AnalyzerID: fmt.Sprintf("golangci-lint/%s", issue.FromLinter),
			Tool:       "golangci-lint",
			Severity:   severity,
			Category:   finding.CatSyntax,
			File:       name,
			Line:       issue.Pos.Line,
			Message:    issue.Text,
		})
	}
	return findings
}

func (analyzer *Analyzer) escapedFinding(issue lintIssue) finding.Finding {
	return analyzer.failure.At(
		issue.Pos.Filename,
		issue.Pos.Line,
		fmt.Sprintf(
			"%s: %s names a file outside the analysed project",
			issue.FromLinter,
			issue.Text,
		),
		"check the config's run.relative-path-mode, or run `golangci-lint cache clean` "+
			"if the cache is stale",
	)
}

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
