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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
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
	if len(cfg.commands) == 0 {
		return nil
	}
	commands, findings := analyzer.available(withFiles(cfg.commands, jobs))
	if len(commands) == 0 {
		return findings
	}
	root, err := prepare(jobs)
	if err != nil {
		return append(
			findings,
			analyzer.reporter.At("", 0, err.Error(), "check the temp directory"),
		)
	}
	defer func() { _ = os.RemoveAll(root) }()
	return append(findings, runAll(jobs, commands, cfg)...)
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

func (analyzer *Analyzer) available(commands [][]string) ([][]string, []finding.Finding) {
	var usable [][]string
	var findings []finding.Finding
	for _, command := range commands {
		if _, err := exec.LookPath(command[0]); err != nil {
			reason := " is not on PATH"
			if errors.Is(err, exec.ErrDot) {
				reason = " resolves to a relative path; skipped"
			}
			hit := analyzer.reporter.At(
				"", 0, command[0]+reason+", so format drift is unchecked",
				"install the formatter or drop it from the formatters param",
			)
			hit.Severity = finding.SeverityInfo
			findings = append(findings, hit)
			continue
		}
		usable = append(usable, command)
	}
	return usable, findings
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
			if !isUnstyledBiome(work, changed.Extension) {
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

func formattedExtensions() []string {
	return slices.Concat([]string{".go", ".dart", ".py"}, biomeExtensions())
}

func newJob(files source.Provider, file, extension string, content []byte) job {
	work := job{path: file, rel: file, content: content}
	switch extension {
	case ".go":
		work.rel, work.mod = findModule(files, file)
	case ".py":
		work.rel, work.confName, work.mod = findRuffConfig(files, file)
	case ".ts", ".tsx", ".js", ".mjs", ".svelte":
		work.rel, work.confName, work.mod = findBiomeConfig(files, file)
	}
	return work
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:     ID,
		Rule:   "formatter-drift",
		Params: []string{ParamFormatters, ParamMaxLen, ParamConcurrency, ParamTimeout},
	}
}
