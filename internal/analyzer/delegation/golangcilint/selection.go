package golangcilint

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type Runner string

const (
	RunnerAuto     Runner = "auto"
	RunnerVXC      Runner = "vxc"
	RunnerGolangci Runner = "golangci"
)

var errNoLinter = errors.New("no linter binary found")

type Extent string

const (
	ExtentModules         Extent = ""
	ExtentChangedPackages Extent = "changed-packages"
)

type Selection struct {
	Runner  Runner
	VXCPath string
	Extent  Extent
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
		return analyzer.forcedRunner(RunnerVXC, vxcPath)
	case RunnerGolangci:
		return analyzer.forcedRunner(RunnerGolangci, analyzer.path)
	case RunnerAuto:
	}
	return analyzer.autoRunner(vxcPath, configFlag)
}

//nolint:ireturn // the runner is a Strategy chosen once per Analyze.
func (analyzer *Analyzer) autoRunner(vxcPath, configFlag string) (lintRunner, error) {
	vxcFound, vxcErr := analyzer.selection.Extent.lookVXC(vxcPath)
	if vxcErr != nil && analyzer.selection.VXCPath != "" &&
		analyzer.selection.Extent == ExtentChangedPackages {
		return nil, fmt.Errorf("the vxc PULSARULES_VXC names: %w", vxcErr)
	}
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
func (analyzer *Analyzer) forcedRunner(runner Runner, path string) (lintRunner, error) {
	look := exec.LookPath
	if runner == RunnerVXC {
		look = analyzer.selection.Extent.lookVXC
	}
	found, err := look(path)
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
	batches(packages []string) [][]string
	invocation(target lintTarget, configFlag string) invocation
	gateArgs(configFlag string) []string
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
	env   []string
	args  []string
	roots lintRoots
}

type severitySection struct {
	Severity struct {
		Default string `yaml:"default"`
		Rules   []struct {
			Severity string `yaml:"severity"`
		} `yaml:"rules"`
	} `yaml:"severity"`
}

func (section severitySection) raises() bool {
	values := make([]string, 0, 1+len(section.Severity.Rules))
	values = append(values, section.Severity.Default)
	for _, rule := range section.Severity.Rules {
		values = append(values, rule.Severity)
	}
	// The same test the golangci-lint decoder applies to a row's Severity.
	return slices.ContainsFunc(values, func(value string) bool {
		return strings.Contains(value, "error")
	})
}

func vxcHonors(configPath string) bool {
	if configPath == "" {
		return true
	}
	if filepath.Ext(configPath) == ".toml" {
		return false
	}
	//nolint:gosec // configPath comes from the project's configured linter file.
	content, err := os.ReadFile(configPath)
	if err != nil {
		return false
	}
	var section severitySection
	if err = safeyaml.Unmarshal(content, &section); err != nil {
		return false
	}
	return !section.raises()
}
