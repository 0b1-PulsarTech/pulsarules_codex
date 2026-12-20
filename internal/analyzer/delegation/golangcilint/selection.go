package golangcilint

import (
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Runner string

const (
	RunnerAuto     Runner = "auto"
	RunnerVXC      Runner = "vxc"
	RunnerGolangci Runner = "golangci"
)

var errNoLinter = errors.New("no linter binary found")

type Selection struct {
	Runner  Runner
	VXCPath string
}

func ParseRunner(raw string) (Runner, bool) {
	switch runner := Runner(strings.ToLower(strings.TrimSpace(raw))); runner {
	case "", RunnerAuto:
		return RunnerAuto, true
	case RunnerVXC, RunnerGolangci:
		return runner, true
	default:
		return RunnerAuto, false
	}
}

//nolint:ireturn // the runner is a Strategy chosen once per Analyze.
func (analyzer *Analyzer) selectRunner(configured Runner, configFlag string) (lintRunner, error) {
	forced := analyzer.selection.Runner
	if forced == "" || forced == RunnerAuto {
		forced, _ = ParseRunner(string(configured))
	}
	const defaultVXCBinary = "vxc"
	vxcPath := cmp.Or(analyzer.selection.VXCPath, defaultVXCBinary)
	switch forced {
	case RunnerVXC:
		return forcedRunner(RunnerVXC, vxcPath)
	case RunnerGolangci:
		return forcedRunner(RunnerGolangci, analyzer.path)
	case RunnerAuto:
	}
	return analyzer.autoRunner(vxcPath, configFlag)
}

//nolint:ireturn // the runner is a Strategy chosen once per Analyze.
func (analyzer *Analyzer) autoRunner(vxcPath, configFlag string) (lintRunner, error) {
	vxcFound, vxcErr := exec.LookPath(vxcPath)
	_, golangciErr := exec.LookPath(analyzer.path)
	hasGolangci := analyzer.path != "" && golangciErr == nil
	// Auto never changes the gate's outcome: a config vxc cannot honor stays on golangci-lint.
	if vxcErr == nil && (!hasGolangci || vxcHonors(configFlag)) {
		return vxcRunner{path: vxcFound}, nil
	}
	if analyzer.path == "" {
		return nil, nil
	}
	if !hasGolangci {
		return nil, fmt.Errorf("look up %s: %w", analyzer.path, errNoLinter)
	}
	return golangciRunner{path: analyzer.path}, nil
}

//nolint:ireturn // the runner is a Strategy chosen once per Analyze.
func forcedRunner(runner Runner, path string) (lintRunner, error) {
	found, err := exec.LookPath(path)
	if path == "" || err != nil {
		return nil, fmt.Errorf(
			"linter %s is forced (config linter: or PULSARULES_LINTER) but its binary %q was not found",
			runner,
			path,
		)
	}
	if runner == RunnerVXC {
		return vxcRunner{path: found}, nil
	}
	return golangciRunner{path: path}, nil
}

type lintRunner interface {
	name() string
	binary() string
	prepareConfig(configFlag string) (runConfig, error)
	invocation(projectDir, moduleDir, configFlag string) invocation
	exitCodes() []int
	hasLock() bool
	decode(stdout []byte) ([]lintIssue, error)
}

type runConfig struct {
	path      string
	remove    func()
	unhonored []string
}

type invocation struct {
	dir   string
	args  []string
	roots lintRoots
}
