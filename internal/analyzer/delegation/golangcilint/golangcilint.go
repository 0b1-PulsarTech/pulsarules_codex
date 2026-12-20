package golangcilint

import (
	"fmt"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func forcedLinters() []string {
	// Forced via -E on every delegated run: against silence, not an explicit opt-out.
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
	if analyzer.runner == "vxc" {
		temporaryConfig, cleanup, err := forcedVXCConfig(resolvedConfigFlag(projectDir, configPath))
		if err != nil {
			return []finding.Finding{analyzer.failure.New("vxc config failed: " + err.Error())}
		}
		configPath = temporaryConfig
		defer cleanup()
	}
	if hasGoWork(projectDir) {
		return analyzer.runPerModule(projectDir, configPath, selected)
	}

	return analyzer.runSingle(projectDir, configPath)
}

func (analyzer *Analyzer) runPerModule(
	projectDir, configPath string,
	selected []string,
) []finding.Finding {
	modules := selectedLintModules(parseGoWorkModules(projectDir), selected)
	if len(modules) == 0 && len(selected) > 0 {
		return nil
	}
	if len(modules) == 0 {
		return analyzer.runSingle(projectDir, configPath)
	}

	configFlag := resolvedConfigFlag(projectDir, configPath)

	roots := newLintRoots(projectDir, configFlag)
	allFindings := analyzer.forcedBaselineFindings(configFlag)
	for _, mod := range modules {
		modDir := filepath.Join(projectDir, mod)
		workDir, target := projectDir, modDir+"/..."
		moduleRoots := roots
		if analyzer.runner == "vxc" {
			workDir, target = modDir, "./..."
			moduleRoots = lintRoots{project: projectDir, anchor: modDir}
		}
		result, err := analyzer.run(workDir, lintArgs(target, configFlag, analyzer.runner))
		parsed := analyzer.parseOutput(result, err, moduleRoots)
		allFindings = append(allFindings, parsed...)
	}
	return allFindings
}

func selectedLintModules(available, selected []string) []string {
	if len(selected) == 0 {
		return available
	}
	wanted := make(map[string]struct{}, len(selected))
	for _, module := range selected {
		wanted[filepath.Clean(module)] = struct{}{}
	}
	modules := make([]string, 0, len(selected))
	for _, module := range available {
		if _, ok := wanted[filepath.Clean(module)]; ok {
			modules = append(modules, module)
		}
	}
	return modules
}

func (analyzer *Analyzer) runSingle(projectDir, configPath string) []finding.Finding {
	configFlag := resolvedConfigFlag(projectDir, configPath)
	result, err := analyzer.run(projectDir, lintArgs("./...", configFlag, analyzer.runner))
	rootConfig := configFlag
	if analyzer.runner == "vxc" {
		rootConfig = ""
	}
	parsed := analyzer.parseOutput(result, err, newLintRoots(projectDir, rootConfig))
	return append(analyzer.forcedBaselineFindings(configFlag), parsed...)
}

func (analyzer *Analyzer) runOnce(projectDir string, args []string) (process.Result, error) {
	result, err := command.Execute(process.Command{
		Name:    analyzer.path,
		Args:    args,
		Dir:     projectDir,
		Timeout: analyzer.timeout,
	})
	if err != nil {
		// %w keeps *process.Error (and the *exec.ExitError it wraps) reachable through
		// command.Classify.
		return result, fmt.Errorf("run %s: %w", analyzer.runnerName(), err)
	}
	return result, nil
}

func (analyzer *Analyzer) runnerName() string {
	if analyzer.runner == "vxc" {
		return "vxc"
	}
	return "golangci-lint"
}

func lintArgs(target, configFlag, runner string) []string {
	if runner == "vxc" {
		args := []string{
			"lint",
			"-delegate=false",
			"-format",
			"json",
			"-max-issues-per-linter",
			"0",
			"-max-same-issues",
			"0",
		}
		if configFlag != "" {
			args = append(args, "-config", configFlag)
		}
		return append(args, target)
	}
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
