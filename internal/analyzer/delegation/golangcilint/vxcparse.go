package golangcilint

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var (
	errNoArray   = errors.New("no json array opens a line of the output")
	errVXCDecode = errors.New("decode issue array")
)

type vxcIssue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type disabledVXCLinter struct {
	name   string
	reason string
}

func disabledVXCLinters() []disabledVXCLinter {
	return []disabledVXCLinter{{
		name: "nolint-unused",
		reason: "vxc#817: vxc v0.5.1 calls a //nolint directive unused even where it suppresses " +
			"a finding, and golangci-lint has no such rule while nolintlint stays off",
	}}
}

func parseVXCIssues(stdout []byte) ([]lintIssue, error) {
	array, err := extractArray(stdout)
	if err != nil {
		return nil, err
	}
	var rows []vxcIssue
	if err = json.Unmarshal(array, &rows); err != nil {
		return nil, fmt.Errorf("%w: %w", errVXCDecode, err)
	}
	issues := make([]lintIssue, 0, len(rows))
	for _, row := range rows {
		if isDisabledVXCLinter(row.Rule) {
			continue
		}
		// vxc v0.5.1 prints "error" for every row and ignores the config's severity section,
		// so the field carries nothing golangci-lint would have reported.
		issues = append(issues, lintIssue{
			FromLinter: row.Rule,
			Text:       row.Message,
			Pos:        lintPos{Filename: row.File, Line: row.Line},
		})
	}
	return issues, nil
}

func isDisabledVXCLinter(name string) bool {
	for _, disabled := range disabledVXCLinters() {
		if disabled.name == name {
			return true
		}
	}
	return false
}

func extractArray(stdout []byte) ([]byte, error) {
	rest := stdout
	for len(rest) > 0 {
		line, tail, _ := bytes.Cut(rest, []byte("\n"))
		if bytes.HasPrefix(bytes.TrimLeft(line, " \t"), []byte("[")) {
			return bytes.TrimSpace(rest), nil
		}
		rest = tail
	}
	return nil, errNoArray
}

var _ lintRunner = vxcRunner{}

type vxcRunner struct {
	path string
}

func (extent Extent) lookVXC(name string) (string, error) {
	found, err := exec.LookPath(name)
	if err == nil {
		return found, nil
	}
	// The full run and the gate choose from PATH alone, so their linter does not change.
	if extent != ExtentChangedPackages {
		return "", fmt.Errorf("look up %s: %w", name, err)
	}
	// `go install` puts it here, and a worker's shell may leave these off PATH.
	dirs := []string{os.Getenv("GOBIN")}
	for _, root := range filepath.SplitList(os.Getenv("GOPATH")) {
		dirs = append(dirs, filepath.Join(root, "bin"))
	}
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		dirs = append(dirs, filepath.Join(home, "go", "bin"))
	}
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) || filepath.Base(name) != name {
			continue
		}
		if installed, lookErr := exec.LookPath(filepath.Join(dir, name)); lookErr == nil {
			return installed, nil
		}
	}
	return "", fmt.Errorf("look up %s: %w", name, err)
}

func (vxcRunner) name() string { return "vxc" }

func (lint vxcRunner) binary() string { return lint.path }

func (vxcRunner) prepareConfig(configFlag string) (runConfig, error) {
	return forcedVXCConfig(configFlag)
}

func (vxcRunner) batches(packages []string) [][]string {
	var calls [][]string
	for _, dir := range packages {
		// vxc v0.5.1 lints a directory with everything below it, so an ancestor covers it.
		isCovered := slices.ContainsFunc(calls, func(batch []string) bool {
			return batch[0] == "." || strings.HasPrefix(dir, batch[0]+"/")
		})
		if !isCovered {
			// One call each: vxc loads the whole tree below the common parent of its arguments.
			calls = append(calls, []string{dir})
		}
	}
	return calls
}

func (vxcRunner) invocation(target lintTarget, configFlag string) invocation {
	paths := []string{"./..."}
	if len(target.packages) > 0 {
		paths = target.packageDirs(target.module)
	}
	// vxc refuses a go.work root that is not a module, and reports paths relative to its cwd.
	return invocation{
		dir:   target.module,
		args:  vxcArgs(configFlag, paths...),
		roots: lintRoots{project: target.project, anchor: filepath.Clean(target.module)},
	}
}

func (vxcRunner) gateArgs(configFlag string) []string {
	// -delegate=false keeps vxc from starting golangci-lint, as the governance run does.
	args := []string{"lint", "-delegate=false"}
	if configFlag != "" {
		args = append(args, "-config", configFlag)
	}
	return append(args, "./...")
}

func (vxcRunner) exitCodes() []int {
	// vxc v0.5.1 exits 7 on a typecheck error with an empty array, so only 1 means findings.
	const issuesFound = 1
	return []int{issuesFound}
}

func (vxcRunner) hasLock() bool { return false }

func (vxcRunner) decode(stdout []byte) ([]lintIssue, error) {
	return parseVXCIssues(stdout)
}

func vxcArgs(configFlag string, targets ...string) []string {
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
	return append(args, targets...)
}
