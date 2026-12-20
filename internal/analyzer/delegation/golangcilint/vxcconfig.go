package golangcilint

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

var (
	errConfigShape  = errors.New("unexpected linter config shape")
	errConfigDecode = errors.New("decode linter config")
)

func forcedVXCConfig(configPath string) (runConfig, error) {
	var root yaml.Node
	dir := ""
	if configPath != "" {
		//nolint:gosec // configPath comes from the project's configured linter file.
		content, err := os.ReadFile(configPath)
		if err != nil {
			return runConfig{}, fmt.Errorf("read linter config: %w", err)
		}
		if err = safeyaml.Unmarshal(content, &root); err != nil {
			return runConfig{}, fmt.Errorf("%w: %w", errConfigDecode, err)
		}
		dir = filepath.Dir(configPath)
	}
	if err := ensureEnabledLinters(&root); err != nil {
		return runConfig{}, err
	}
	// Beside the original, so paths the config resolves against its own dir keep resolving.
	file, err := os.CreateTemp(dir, ".pulsarules-vxc-*.yml")
	if err != nil {
		return runConfig{}, fmt.Errorf("create temporary linter config: %w", err)
	}
	remove := func() { _ = os.Remove(file.Name()) }
	if err = yaml.NewEncoder(file).Encode(&root); err != nil {
		_ = file.Close()
		remove()
		return runConfig{}, fmt.Errorf("write temporary linter config: %w", err)
	}
	if err = file.Close(); err != nil {
		remove()
		return runConfig{}, fmt.Errorf("close temporary linter config: %w", err)
	}
	return runConfig{
		path:      filepath.Clean(file.Name()),
		remove:    remove,
		unhonored: unhonoredSections(&root),
	}, nil
}

func unhonoredSections(root *yaml.Node) []string {
	if mappingValue(root.Content[0], "severity") == nil {
		return nil
	}
	return []string{"severity"}
}

func ensureEnabledLinters(root *yaml.Node) error {
	if root.Kind == 0 {
		root.Kind = yaml.DocumentNode
		root.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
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
