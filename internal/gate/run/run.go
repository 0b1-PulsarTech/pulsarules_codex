package run

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type (
	Streamer func(context.Context, process.Command, process.Sink) (process.StreamResult, error)
	Executor func(context.Context, process.Command) (process.Result, error)
)

type Options struct {
	Meta     report.Meta
	Project  string
	Binary   string
	LogDir   string
	TmpDir   string
	Settings gatecfg.Settings
	Stream   Streamer
	Exec     Executor
	Getenv   func(string) string
}

type Runner struct {
	opts      Options
	memoryMax int64
	memoryCap string

	historyDiags map[string][]lintformat.Diagnostic
}

func New(opts Options) *Runner {
	if opts.Stream == nil {
		opts.Stream = process.Stream
	}
	if opts.Exec == nil {
		opts.Exec = process.Run
	}
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	return &Runner{
		opts: opts, memoryMax: parseSize(opts.Settings.MemoryMax),
		historyDiags: map[string][]lintformat.Diagnostic{},
	}
}

func (runner *Runner) Run(ctx context.Context, plan gate.Plan) report.Report {
	rep := report.Report{Meta: runner.opts.Meta}
	for _, step := range plan {
		rep.Steps = append(rep.Steps, runner.runStep(ctx, step))
	}
	if runner.memoryCap != "" {
		rep.MemoryCap = runner.memoryCap
	}
	return rep
}

func (runner *Runner) runStep(ctx context.Context, step gate.Step) report.Step {
	result := report.Step{
		ID: step.ID, Kind: string(step.Kind), Source: string(step.Source), Dir: step.Dir,
	}
	if !step.IsRunnable() {
		result.Status, result.Summary = notRunStatus(step), step.Reason
		return result
	}
	start := time.Now()
	var ran report.Step
	if step.Source == gate.SourceBuiltin {
		ran = runner.runBuiltin(ctx, step)
	} else {
		ran = runner.runExternal(ctx, step)
	}
	ran.ID, ran.Kind, ran.Source, ran.Dir = result.ID, result.Kind, result.Source, result.Dir
	ran.Duration = time.Since(start)
	return ran
}

func notRunStatus(step gate.Step) report.Status {
	switch step.Status {
	case gate.StatusUntrusted:
		return report.Untrusted
	case gate.StatusUnavailable:
		if !step.Optional {
			return report.Unavailable
		}
	}
	return report.Skip
}

func (runner *Runner) env(ctx context.Context, step gate.Step) []string {
	dir := filepath.Join(runner.opts.Project, step.Dir)
	pairs := runner.withAmbientGoFlags(ctx, dir, append([]string(nil), step.Env...))
	if runner.opts.TmpDir == "" {
		return pairs
	}
	for _, name := range []string{"TMPDIR", "TEMP", "TMP"} {
		pairs = append(pairs, name+"="+runner.opts.TmpDir)
	}
	return pairs
}

func (runner *Runner) noteCap(status process.CapStatus) {
	if runner.memoryMax <= 0 || runner.memoryCap != "" {
		return
	}
	runner.memoryCap = "enforced " + runner.opts.Settings.MemoryMax
	if !status.Enforced {
		runner.memoryCap = strings.TrimSpace("not enforced (" + status.Note + ")")
	}
}

func (runner *Runner) relative(path string) string {
	rel, err := filepath.Rel(runner.opts.Project, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}

func parseSize(raw string) int64 {
	const unit = 1024
	digits := strings.TrimRight(raw, "KMGTkmgt")
	count, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || count <= 0 {
		return 0
	}
	factor := int64(1)
	for _, suffix := range "KMGT" {
		factor *= unit
		if strings.EqualFold(raw[len(digits):], string(suffix)) {
			return count * factor
		}
	}
	return count
}
