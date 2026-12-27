package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

const (
	exitUnknownErr = 1
)

type exitCoder interface {
	error
	ExitCode() int
}

func (runner *Runner) runBuiltin(ctx context.Context, step gate.Step) report.Step {
	const maxSarifBytes = 64 << 20
	argv := runner.Argv(step)
	cmd := process.Command{
		Name: argv[0], Args: argv[1:], Dir: runner.opts.Project,
		Timeout: step.Timeout, Env: runner.env(ctx, step), MaxOutput: maxSarifBytes,
		MemoryMax: runner.memoryMax, AllowUncapped: true,
	}
	if step.Kind == gate.KindLeak {
		if diags, isCached := runner.historyDiags[step.Options["range"]]; isCached {
			out := judgeLeak(step, diags)
			out.Log = runner.writeLog(step, diags, "")
			return out
		}
	}
	res, err := runner.opts.Exec(ctx, cmd)
	runner.noteCap(res.Cap)
	exit := exitOf(err)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return report.Step{Status: report.Unavailable, Summary: "tool missing: " + cmd.Name}
	case isTimeout(err):
		return report.Step{
			Status: report.Fail, Exit: exit, Summary: "timed out after " + step.Timeout.String(),
		}
	case step.Kind == gate.KindValidate:
		return validateResult(res, err)
	}
	diags, decodeErr := lintformat.DecodeSARIF([]byte(res.Stdout))
	if decodeErr != nil {
		return report.Step{
			Status: report.Fail, Exit: max(exit, exitUnknownErr),
			Summary: "unreadable governance output", Tail: lastLines(res.Stderr),
		}
	}
	if step.Kind == gate.KindHistory {
		runner.historyDiags[step.Options["range"]] = diags
	}
	out := runner.judge(step, diags, res.Stderr, err)
	out.Exit = exit
	out.Log = runner.writeLog(step, diags, res.Stderr)
	return out
}

func (runner *Runner) Argv(step gate.Step) []string {
	if step.Source != gate.SourceBuiltin {
		return step.Run
	}
	return append([]string{runner.opts.Binary}, runner.builtinArgs(step)...)
}

func (runner *Runner) builtinArgs(step gate.Step) []string {
	if step.Kind == gate.KindValidate {
		return []string{"validate"}
	}
	scope := step.Options["scope"]
	if step.Kind == gate.KindLeak {
		scope = "history"
	}
	args := []string{"governance", "--project", runner.opts.Project, "--scope", scope}
	if step.Options["all_files"] == "true" {
		args = append(args, "--all-files")
	}
	if base := step.Options["base"]; base != "" {
		args = append(args, "--base", base)
	}
	if step.Options["new_findings"] == "true" {
		args = append(args, "--new-findings")
	}
	if rng := step.Options["range"]; rng != "" {
		args = append(args, "--range", rng)
	}
	args = append(args, "--format", "sarif")
	if runner.opts.Settings.RequireTools && step.Kind != gate.KindLeak {
		args = append(args, "--require-tools")
	}
	return args
}

func exitOf(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := errors.AsType[exitCoder](err); ok {
		return exitErr.ExitCode()
	}
	return exitUnknownErr
}

func validateResult(res process.Result, err error) report.Step {
	if err != nil {
		return report.Step{
			Status: report.Fail, Exit: exitOf(err), Summary: "validate failed",
			Tail: lastLines(res.Stderr + "\n" + res.Stdout),
		}
	}
	return report.Step{Status: report.Pass, Summary: cleanLine(lastLine(res.Stdout), "ok")}
}

func (runner *Runner) writeLog(
	step gate.Step, diags []lintformat.Diagnostic, stderr string,
) string {
	if runner.opts.LogDir == "" {
		return ""
	}
	var body strings.Builder
	for _, diag := range diags {
		body.WriteString(diagLine(diag) + "\n")
	}
	body.WriteString(stderr + "\n")
	path := filepath.Join(runner.opts.LogDir, logName(step.ID)+".log")
	if createDir := os.MkdirAll(runner.opts.LogDir, 0o750); createDir != nil {
		return ""
	}
	if writeErr := os.WriteFile(path, []byte(body.String()), 0o600); writeErr != nil {
		return ""
	}
	return runner.relative(path)
}

func diagLine(diag lintformat.Diagnostic) string {
	where := ""
	if diag.File != "" {
		where = fmt.Sprintf(" %s:%d", diag.File, diag.Line)
	}
	return fmt.Sprintf("%s [%s]%s %s", diag.Code, diag.Severity, where, diag.Message)
}
