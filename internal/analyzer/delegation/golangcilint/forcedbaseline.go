package golangcilint

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type disabledLinters struct {
	Linters struct {
		Disable []string `yaml:"disable"`
	} `yaml:"linters"`
}

func (analyzer *Analyzer) forcedBaselineFindings(configPath string) []finding.Finding {
	// A toml config cannot be read here; -E still forces the linters on golangci-lint.
	if configPath == "" || filepath.Ext(configPath) == ".toml" {
		return nil
	}
	//nolint:gosec // path resolved from the analysed project dir, not from user input.
	raw, err := os.ReadFile(configPath)
	// A missing or unreadable config disables nothing, which is the case -E already wins.
	if err != nil {
		return nil
	}
	forcedLinters := forcedLinters()
	var cfg disabledLinters
	if err = safeyaml.Unmarshal(raw, &cfg); err != nil {
		return []finding.Finding{analyzer.warning.At(configPath, 0, fmt.Sprintf(
			"cannot read the golangci-lint config, so the forced baseline "+
				"(%v) cannot be confirmed: %v",
			forcedLinters,
			err,
		), "fix the YAML so the forced-linter baseline can be verified")}
	}

	var findings []finding.Finding
	for _, linter := range cfg.Linters.Disable {
		if !slices.Contains(forcedLinters, linter) {
			continue
		}
		// An explicit disable beats -E (golangci-lint v2.12.2) and the enable list (vxc v0.5.1),
		// and silently: the run reports nothing for that linter.
		findings = append(findings, analyzer.warning.At(configPath, 0, fmt.Sprintf(
			"linters.disable turns off %q, which this baseline forces; "+
				"an explicit disable wins over the forcing, so that check silently reports nothing",
			linter,
		), fmt.Sprintf("drop %q from linters.disable, or accept the gap knowingly", linter)))
	}
	return findings
}

func ensureEnabledLinters(root *yaml.Node) error {
	if root.Kind == 0 {
		root.Kind = yaml.DocumentNode
		// vxc reads a config without a version as one that enables nothing by default.
		version := []*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "version"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "2"},
		}
		root.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map", Content: version}}
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return fmt.Errorf("top level is not a mapping: %w", errConfigShape)
	}
	linters, err := childOfKind(doc, "linters", yaml.MappingNode, "!!map")
	if err != nil {
		return err
	}
	enabled, err := childOfKind(linters, "enable", yaml.SequenceNode, "!!seq")
	if err != nil {
		return err
	}
	for _, name := range forcedLinters() {
		if !hasScalar(enabled, name) {
			enabled.Content = append(
				enabled.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			)
		}
	}
	return nil
}

func childOfKind(parent *yaml.Node, key string, kind yaml.Kind, tag string) (*yaml.Node, error) {
	child := mappingValue(parent, key)
	if child == nil {
		child = &yaml.Node{Kind: kind, Tag: tag}
		parent.Content = append(
			parent.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
			child,
		)
		return child, nil
	}
	if child.Kind == yaml.ScalarNode && child.Tag == "!!null" {
		*child = yaml.Node{Kind: kind, Tag: tag}
		return child, nil
	}
	if child.Kind != kind {
		return nil, fmt.Errorf("%s is not a %s: %w", key, tag, errConfigShape)
	}
	return child, nil
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

func hasScalar(node *yaml.Node, value string) bool {
	for _, child := range node.Content {
		if child.Value == value {
			return true
		}
	}
	return false
}
