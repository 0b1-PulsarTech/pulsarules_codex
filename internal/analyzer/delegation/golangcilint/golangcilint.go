package golangcilint

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func forcedLinters() []string {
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
	projectDir, configPath string,
	selected []string,
) []finding.Finding {
	configFlag := resolvedConfigFlag(projectDir, configPath)
	allFindings := analyzer.forcedBaselineFindings(configFlag)
	prepared, err := analyzer.lint.prepareConfig(configFlag)
	if err != nil {
		reason := fmt.Sprintf("%s config failed: %s", analyzer.lint.name(), err)
		return append(allFindings, analyzer.failure.New(reason))
	}
	defer prepared.remove()
	allFindings = append(allFindings, analyzer.unhonoredFindings(configFlag, prepared)...)
	moduleDirs := []string{projectDir}
	if hasGoWork(projectDir) {
		modules := selectedLintModules(parseGoWorkModules(projectDir), selected)
		if len(modules) == 0 && len(selected) > 0 {
			return nil
		}
		if len(modules) > 0 {
			moduleDirs = make([]string, 0, len(modules))
		}
		for _, mod := range modules {
			moduleDirs = append(moduleDirs, filepath.Join(projectDir, mod))
		}
	}
	for _, moduleDir := range moduleDirs {
		call := analyzer.lint.invocation(projectDir, moduleDir, prepared.path)
		result, runErr := analyzer.run(call.dir, call.args)
		allFindings = append(allFindings, analyzer.parseOutput(result, runErr, call.roots)...)
	}
	return allFindings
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

func (analyzer *Analyzer) runOnce(projectDir string, args []string) (process.Result, error) {
	result, err := command.Execute(process.Command{
		Name:    analyzer.lint.binary(),
		Args:    args,
		Dir:     projectDir,
		Timeout: analyzer.timeout,
	})
	if err != nil {
		// %w keeps *process.Error (and the *exec.ExitError it wraps) reachable through
		// command.Classify.
		return result, fmt.Errorf("run %s: %w", analyzer.lint.name(), err)
	}
	return result, nil
}

func lintArgs(target, configFlag string) []string {
	// Waiting for the lock runs inside the analyzer timeout; only a timed-out wait is "busy".
	args := []string{"run", "--allow-serial-runners", "--output.json.path=stdout"}
	// The default caps keep an arbitrary few rows per linter and text, so rows vary per run.
	args = append(args, "--max-issues-per-linter=0", "--max-same-issues=0")
	// -E adds the forced linters on top of the target's own config; it never replaces it.
	for _, linter := range forcedLinters() {
		args = append(args, "-E", linter)
	}
	if configFlag != "" {
		args = append(args, "--config", configFlag)
	}
	return append(args, target)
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

func (golangciRunner) invocation(projectDir, moduleDir, configFlag string) invocation {
	target := "./..."
	if moduleDir != projectDir {
		target = moduleDir + "/..."
	}
	return invocation{
		dir:   projectDir,
		args:  lintArgs(target, configFlag),
		roots: newLintRoots(projectDir, configFlag),
	}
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

func removeOnSignal(remove func()) func() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	release := watchCopy(signals, remove, func(received os.Signal) {
		signal.Stop(signals)
		// Default handling is back, so the same signal now ends the process as it would have.
		if self, err := os.FindProcess(os.Getpid()); err == nil {
			_ = self.Signal(received)
		}
	})
	return func() {
		signal.Stop(signals)
		release()
	}
}

func watchCopy(signals <-chan os.Signal, remove func(), raise func(os.Signal)) func() {
	done := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		select {
		case received := <-signals:
			remove()
			raise(received)
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-exited
		remove()
	}
}
