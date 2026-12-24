package golangcilint

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func ForcedLinters() []string {
	// Forced on every run (-E, or the vxc copy's enable list): against silence, not an opt-out.
	return []string{
		"paralleltest",
		"tparallel",
		"thelper",
		"forcetypeassert",
		"nilerr",
	}
}

func (analyzer *Analyzer) runLint(
	ctx *pass.Context, configPath string, targets []lintTarget,
) []finding.Finding {
	if len(targets) == 0 {
		return nil
	}
	configFlag := ConfigPath(ctx.ProjectDir, configPath)
	allFindings := analyzer.forcedBaselineFindings(configFlag)
	prepared, err := analyzer.lint.prepareConfig(configFlag)
	if err != nil {
		reason := fmt.Sprintf("%s config failed: %s", analyzer.lint.name(), err)
		return append(allFindings, analyzer.failure.New(reason))
	}
	defer prepared.remove()
	allFindings = append(allFindings, analyzer.unhonoredFindings(configFlag, prepared)...)
	for _, target := range targets {
		if analyzer.selection.Extent != ExtentChangedPackages {
			allFindings = append(allFindings, analyzer.lintOnce(ctx, target, prepared.path)...)
			continue
		}
		for _, batch := range analyzer.lint.batches(target.packages) {
			call := target
			call.packages = batch
			found := analyzer.lintOnce(ctx, call, prepared.path)
			allFindings = append(allFindings, target.keep(found)...)
		}
	}
	return allFindings
}

func (analyzer *Analyzer) lintOnce(
	ctx *pass.Context, target lintTarget, configFlag string,
) []finding.Finding {
	// Both linters exit 5 when build tags leave a named package without a file to judge.
	const noGoFiles = 5
	call := analyzer.lint.invocation(target, configFlag)
	result, runErr := analyzer.run(call)
	_, code := command.Classify(runErr, analyzer.lint.exitCodes())
	if code == noGoFiles && analyzer.selection.Extent == ExtentChangedPackages {
		names := strings.Join(target.packageDirs(target.project), ", ")
		ctx.Gaps.Report("no Go file builds in " + cmp.Or(names, target.module))
		return nil
	}
	return analyzer.parseOutput(result, runErr, call.roots)
}

func (analyzer *Analyzer) unhonoredFindings(
	configFlag string,
	prepared runConfig,
) []finding.Finding {
	if len(prepared.unhonored) == 0 {
		return nil
	}
	return []finding.Finding{analyzer.warning.At(configFlag, 0, fmt.Sprintf(
		"%s ignores the config section(s) %s, so every finding it reports is a warning",
		analyzer.lint.name(), strings.Join(prepared.unhonored, ", "),
	), "force golangci-lint with linter: golangci where those severities matter")}
}

func (analyzer *Analyzer) runOnce(call invocation) (process.Result, error) {
	result, err := command.Execute(process.Command{
		Name:    analyzer.lint.binary(),
		Args:    call.args,
		Dir:     call.dir,
		Env:     call.env,
		Timeout: analyzer.timeout,
	})
	if err != nil {
		// %w keeps *process.Error (and the *exec.ExitError it wraps) reachable through
		// command.Classify.
		return result, fmt.Errorf("run %s: %w", analyzer.lint.name(), err)
	}
	return result, nil
}

func lintArgs(configFlag string, targets ...string) []string {
	// Waiting for the lock runs inside the analyzer timeout; only a timed-out wait is "busy".
	args := []string{"run", "--allow-serial-runners", "--output.json.path=stdout"}
	// The default caps keep an arbitrary few rows per linter and text, so rows vary per run.
	args = append(args, "--max-issues-per-linter=0", "--max-same-issues=0")
	// -E adds the forced linters on top of the target's own config; it never replaces it.
	for _, linter := range ForcedLinters() {
		args = append(args, "-E", linter)
	}
	if configFlag != "" {
		args = append(args, "--config", configFlag)
	}
	return append(args, targets...)
}

var _ lintRunner = golangciRunner{}

type golangciRunner struct {
	path string
}

func (golangciRunner) name() string { return "golangci-lint" }

func (lint golangciRunner) binary() string { return lint.path }

func (golangciRunner) prepareConfig(configFlag string) (runConfig, error) {
	return runConfig{path: configFlag, remove: func() {}}, nil
}

func (golangciRunner) batches(packages []string) [][]string { return [][]string{packages} }

func (golangciRunner) invocation(target lintTarget, configFlag string) invocation {
	dir := target.project
	if target.isIsolated {
		dir = target.module
	}
	paths := []string{"./..."}
	if target.module != dir {
		paths = []string{target.module + "/..."}
	}
	if len(target.packages) > 0 {
		paths = target.packageDirs(dir)
	}
	return invocation{
		dir: dir, env: target.env(), args: lintArgs(configFlag, paths...),
		roots: newLintRoots(target, configFlag),
	}
}

func (golangciRunner) gateArgs(configFlag string) []string {
	args := []string{"run", "--allow-parallel-runners"}
	if configFlag != "" {
		args = append(args, "--config", configFlag)
	}
	return append(args, "./...")
}

func (golangciRunner) exitCodes() []int {
	const (
		issuesFound    = 1
		errorWasLogged = 7 // pkg/exitcodes: "ran fine, found something", not a failure
	)
	return []int{issuesFound, errorWasLogged}
}

func (golangciRunner) hasLock() bool { return true }

func (golangciRunner) decode(stdout []byte) ([]lintIssue, error) {
	var parsed lintReport
	if err := json.Unmarshal(extractJSON(stdout), &parsed); err != nil {
		return nil, fmt.Errorf("decode report: %w", err)
	}
	return parsed.Issues, nil
}
