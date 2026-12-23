package golangcilint

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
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

func (vxcRunner) name() string { return "vxc" }

func (lint vxcRunner) binary() string { return lint.path }

func (vxcRunner) prepareConfig(configFlag string) (runConfig, error) {
	return forcedVXCConfig(configFlag)
}

func (vxcRunner) invocation(projectDir, moduleDir, configFlag string) invocation {
	// vxc refuses a go.work root that is not a module, and reports paths relative to its cwd.
	return invocation{
		dir:   moduleDir,
		args:  vxcArgs(configFlag),
		roots: lintRoots{project: projectDir, anchor: filepath.Clean(moduleDir)},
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

func vxcArgs(configFlag string) []string {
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
	return append(args, "./...")
}
