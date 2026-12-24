package compile

import (
	"cmp"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

const tool = "go vet"

func Run(ctx *pass.Context, analyzerID string, builds []touched.Build) []finding.Finding {
	reporter := finding.NewReporter(analyzerID, finding.SeverityError, finding.CatSyntax)
	var hits []finding.Finding
	for _, build := range builds {
		result, err := command.Execute(commandFor(ctx.ProjectDir, build))
		const brokenCode = 1
		switch outcome, _ := command.Classify(err, []int{brokenCode}); outcome {
		case command.Completed:
		case command.Reported:
			hits = append(hits, parse(reporter, build.Dir, result.Stderr)...)
		case command.OutputExceeded, command.TimedOut, command.Exited, command.NotRun:
			ctx.Gaps.Report(fmt.Sprintf("whether %s compiles: %s", describe(build), reason(err)))
		}
	}
	return hits
}

func GoFlags(project string) string {
	flags, err := goEnv(project, "GOFLAGS")
	if err != nil {
		return os.Getenv("GOFLAGS")
	}
	return flags
}

func GoWork(project string) string {
	// Without an answer no go.work applies, as when go is missing altogether.
	work, err := goEnv(project, "GOWORK")
	if err != nil {
		return ""
	}
	return work
}

func goEnv(project, name string) (string, error) {
	const lookupTimeout = time.Minute
	// go env also knows what go env -w wrote, which the environment does not show.
	result, err := command.Execute(process.Command{
		Name: "go", Args: []string{"env", name}, Dir: project, Timeout: lookupTimeout,
	})
	if err != nil {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func commandFor(project string, build touched.Build) process.Command {
	const vetTimeout = 5 * time.Minute
	// vet compiles tests too and links nothing; one cheap analyzer keeps it to the compile errors.
	args := []string{"vet", "-buildtag"}
	if len(build.Tags) > 0 {
		args = append(args, "-tags="+strings.Join(build.Tags, ","))
	}
	call := process.Command{
		Name: "go", Args: append(args, build.Patterns...),
		Dir: filepath.Join(project, build.Dir), Timeout: vetTimeout,
	}
	if build.IsIsolated {
		call.Env = []string{"GOWORK=off"}
	}
	return call
}

func describe(build touched.Build) string {
	const shown = 3
	names := build.Patterns[:min(shown, len(build.Patterns))]
	text := cmp.Or(build.Dir, "the workspace") + " (" + strings.Join(names, " ")
	if rest := len(build.Patterns) - shown; rest > 0 {
		text += fmt.Sprintf(" and %d more", rest)
	}
	return text + ")"
}

func reason(err error) string {
	const maxReasonBytes = 200
	return printable.Tail(err.Error(), maxReasonBytes)
}

func parse(reporter finding.Reporter, dir, output string) []finding.Finding {
	var hits []finding.Finding
	for line := range strings.Lines(output) {
		file, place, hasPlace := strings.Cut(strings.TrimPrefix(line, "vet: "), ".go:")
		if !hasPlace || strings.TrimLeft(file, " \t#") != file {
			continue
		}
		row, message, _ := strings.Cut(place, ":")
		number, err := strconv.Atoi(row)
		if err != nil {
			continue
		}
		if _, text, hasColumn := strings.Cut(message, ": "); hasColumn {
			message = text
		}
		hits = append(hits, reporter.At(
			path.Join(dir, filepath.ToSlash(file)+".go"), number, strings.TrimSpace(message), "",
		))
	}
	if len(hits) == 0 && !strings.Contains(output, "no packages to vet") {
		const maxMessageBytes = 2000
		hits = append(hits, reporter.New(cmp.Or(
			printable.Tail(output, maxMessageBytes), tool+" failed and said nothing",
		)))
	}
	for index := range hits {
		hits[index].Tool, hits[index].IsBuildError = tool, true
	}
	return hits
}
