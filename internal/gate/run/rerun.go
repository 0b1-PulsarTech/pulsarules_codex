package run

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/gotestjson"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

const (
	decoderGoTest = "go-test-json"
)

func decodeLog(path string) gotestjson.Outcome {
	//nolint:gosec // G304: the path is a log the runner created under its own log directory.
	raw, err := os.ReadFile(path)
	if err != nil {
		return gotestjson.Outcome{}
	}
	outcome, err := gotestjson.Decode(bytes.NewReader(raw))
	if err != nil {
		return gotestjson.Outcome{}
	}
	return outcome
}

func (runner *Runner) describe(
	step gate.Step, att attempt, status report.Status, reruns int, flaked []string,
) report.Step {
	result := report.Step{
		Status: status, Exit: att.stream.ExitCode, Reruns: reruns,
		Log: runner.relativeLog(att.log), Tail: lastLines(att.stream.Tail),
	}
	failed := gotestjson.Outcome{}
	if step.Decoder == decoderGoTest && att.log != "" {
		failed = decodeLog(att.log)
	}
	switch status {
	case report.Pass:
		result.Summary = passSummary(step, att, failed)
	case report.Flaky:
		result.Summary = "passed on rerun: " + names(flaked)
	case report.Skip:
		result.Summary = "nothing to run"
	case report.Unavailable:
		result.Summary = "tool missing: " + step.Run[0]
	case report.Fail, report.Untrusted:
		result.Summary = failSummary(step, att, failed)
		if len(failed.Failed) > 0 {
			result.Tail = strings.Join(failed.Failed, "\n")
		}
	}
	return result
}

func passSummary(step gate.Step, att attempt, outcome gotestjson.Outcome) string {
	if step.Decoder == decoderGoTest {
		return fmt.Sprintf("%d packages ok", outcome.Passed)
	}
	return cleanLine(lastLine(att.stream.Tail), "ok")
}

func failSummary(step gate.Step, att attempt, outcome gotestjson.Outcome) string {
	switch {
	case isTimeout(att.err):
		return "timed out after " + step.Timeout.String()
	case len(outcome.Failed) > 0:
		return "failed: " + names(outcome.Failed)
	}
	return cleanLine(lastLine(att.stream.Tail), fmt.Sprintf("exit %d", att.stream.ExitCode))
}

func names(packages []string) string {
	const namedPackages = 3
	if len(packages) == 0 {
		return "a rerun"
	}
	shown := packages[:min(len(packages), namedPackages)]
	text := strings.Join(shown, ", ")
	if extra := len(packages) - len(shown); extra > 0 {
		text += fmt.Sprintf(" and %d more", extra)
	}
	return text
}

func lastLine(tail string) string {
	lines := strings.Split(strings.TrimSpace(tail), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func lastLines(tail string) string {
	const tailLines = 10
	lines := strings.Split(strings.TrimSpace(tail), "\n")
	return strings.Join(lines[max(0, len(lines)-tailLines):], "\n")
}

func cleanLine(line, fallback string) string {
	const summaryRune = 120
	if line == "" {
		return fallback
	}
	if utf8.RuneCountInString(line) > summaryRune {
		return string([]rune(line)[:summaryRune])
	}
	return line
}

func (runner *Runner) relativeLog(path string) string {
	if path == "" {
		return ""
	}
	return runner.relative(path)
}
