package golangcilint

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type vxcIssue struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type disabledVXCLinter struct {
	name   string
	reason string
}

func disabledVXCLinters() []disabledVXCLinter {
	return nil
}

func parseVXCissues(jsonOutput []byte) ([]lintIssue, error) {
	var rows []vxcIssue
	if err := json.Unmarshal(jsonOutput, &rows); err != nil {
		return nil, fmt.Errorf("decode issue array: %w", err)
	}
	issues := make([]lintIssue, 0, len(rows))
	for _, row := range rows {
		if isDisabledVXCLinter(row.Rule) {
			continue
		}
		issues = append(issues, lintIssue{
			FromLinter: row.Rule,
			Text:       row.Message,
			Severity:   row.Severity,
			Pos:        lintPos{Filename: row.File, Line: row.Line},
		})
	}
	return issues, nil
}

func isDisabledVXCLinter(name string) bool {
	for _, disabled := range disabledVXCLinters() {
		if disabled.name == name {
			return strings.TrimSpace(disabled.reason) != ""
		}
	}
	return false
}

func extractArray(out []byte) []byte {
	start := -1
	for pos, char := range out {
		if char == '[' {
			start = pos
			break
		}
	}
	if start < 0 {
		return out
	}
	for pos := len(out) - 1; pos >= start; pos-- {
		if out[pos] == ']' {
			return out[start : pos+1]
		}
	}
	return out
}

func forcedVXCConfig(configPath string) (string, func(), error) {
	var root yaml.Node
	if configPath != "" {
		//nolint:gosec // configPath comes from the project's configured linter file.
		content, err := os.ReadFile(configPath)
		if readErr := err; readErr != nil {
			return "", func() {}, fmt.Errorf("read linter config: %w", readErr)
		}
		if decodeErr := yaml.Unmarshal(content, &root); decodeErr != nil {
			return "", func() {}, fmt.Errorf("decode linter config: %w", decodeErr)
		}
	}
	ensureEnabledLinters(&root)
	file, err := os.CreateTemp("", "pulsarules-vxc-*.yml")
	if err != nil {
		return "", func() {}, fmt.Errorf("create temporary linter config: %w", err)
	}
	cleanup := func() { _ = os.Remove(file.Name()) }
	if encodeErr := yaml.NewEncoder(file).Encode(&root); encodeErr != nil {
		_ = file.Close()
		cleanup()
		return "", func() {}, fmt.Errorf("write temporary linter config: %w", encodeErr)
	}
	if closeErr := file.Close(); closeErr != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("close temporary linter config: %w", closeErr)
	}
	return filepath.Clean(file.Name()), cleanup, nil
}

func ensureEnabledLinters(root *yaml.Node) {
	if root.Kind == 0 {
		root.Kind = yaml.DocumentNode
		root.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	doc := root.Content[0]
	linters := mappingValue(doc, "linters")
	if linters == nil {
		linters = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		appendPair(doc, "linters", linters)
	}
	enabled := mappingValue(linters, "enable")
	if enabled == nil {
		enabled = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		appendPair(linters, "enable", enabled)
	}
	for _, name := range forcedLinters() {
		if !hasScalar(enabled, name) {
			enabled.Content = append(
				enabled.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			)
		}
	}
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

func appendPair(node *yaml.Node, key string, value *yaml.Node) {
	node.Content = append(
		node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		value,
	)
}

func hasScalar(node *yaml.Node, value string) bool {
	for _, child := range node.Content {
		if child.Value == value {
			return true
		}
	}
	return false
}
