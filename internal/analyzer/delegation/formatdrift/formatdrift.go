package formatdrift

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

var _ pass.Analyzer = (*Analyzer)(nil)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatProject)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	jobs := changedFiles(ctx)
	if len(jobs) == 0 {
		return nil
	}
	cfg := readSettings(ctx.Params(ID), ctx.Sources)
	if len(cfg.problems) > 0 {
		return analyzer.configErrors(cfg.problems)
	}
	if !cfg.isListed {
		reportMissingAuto(ctx, jobs)
	}
	if len(cfg.commands) == 0 {
		return nil
	}
	commands := available(ctx, withFiles(cfg.commands, jobs))
	if len(commands) == 0 {
		return nil
	}
	root, err := prepare(jobs)
	if err != nil {
		return []finding.Finding{
			analyzer.reporter.At("", 0, err.Error(), "check the temp directory"),
		}
	}
	defer func() { _ = os.RemoveAll(root) }()
	return runAll(jobs, commands, cfg)
}

func (analyzer *Analyzer) configErrors(problems []string) []finding.Finding {
	found := make([]finding.Finding, 0, len(problems))
	for _, problem := range problems {
		found = append(found, analyzer.reporter.At(
			"", 0, "invalid formatter-drift config: "+problem,
			"fix the key under analyzers.formatter-drift.params; nothing was run",
		))
	}
	return found
}

func prepare(jobs []job) (string, error) {
	root, err := os.MkdirTemp("", "pulsarules-formatdrift-*")
	if err != nil {
		return "", fmt.Errorf("make temp dir: %w", err)
	}
	for idx := range jobs {
		jobs[idx].dir = filepath.Join(root, fmt.Sprint(idx))
		if err = os.Mkdir(jobs[idx].dir, 0o700); err != nil {
			_ = os.RemoveAll(root)
			return "", fmt.Errorf("make temp dir: %w", err)
		}
	}
	return root, nil
}

func runAll(jobs []job, commands [][]string, cfg settings) []finding.Finding {
	found := make([][]finding.Finding, len(jobs))
	slots := make(chan struct{}, max(cfg.concurrency, 1))
	var workers sync.WaitGroup
	for idx, work := range jobs {
		slots <- struct{}{}
		workers.Go(func() {
			defer func() { <-slots }()
			found[idx] = checked(work, commands, cfg.timeout)
		})
	}
	workers.Wait()
	return slices.Concat(found...)
}

func available(ctx *pass.Context, commands [][]string) [][]string {
	var usable [][]string
	for _, command := range commands {
		if !appliesTo(ctx, command[0]) {
			continue
		}
		if _, err := exec.LookPath(command[0]); err != nil {
			reason := "binary not found: "
			if errors.Is(err, exec.ErrDot) {
				reason = "resolves to a relative path: "
			}
			ctx.NotRun.Report(ID, reason+command[0])
			continue
		}
		usable = append(usable, command)
	}
	return usable
}

func withFiles(commands [][]string, jobs []job) [][]string {
	return slices.DeleteFunc(slices.Clone(commands), func(command []string) bool {
		return !slices.ContainsFunc(
			jobs,
			func(work job) bool { return formats(command, work.path) },
		)
	})
}

func changedFiles(ctx *pass.Context) []job {
	if ctx.Sources == nil {
		return nil
	}
	var jobs []job
	for _, changed := range ctx.ChangedFiles {
		if !slices.Contains(formattedExtensions(), changed.Extension) || changed.Generated ||
			ctx.Skips.SkipsPath(changed.Path) {
			continue
		}
		if content, ok := ctx.Sources.Read(changed.Path); ok {
			work := newJob(ctx.Sources, changed.Path, changed.Extension, content)
			if !isUnstyled(work, changed.Extension) {
				jobs = append(jobs, work)
			}
		}
	}
	slices.SortFunc(
		jobs,
		func(left, right job) int { return strings.Compare(left.path, right.path) },
	)
	return jobs
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "formatter-drift",
		Summary:  "a changed file the project's formatter would still rewrite",
		Severity: "error",
		Schema:   schema(),
	}
}
