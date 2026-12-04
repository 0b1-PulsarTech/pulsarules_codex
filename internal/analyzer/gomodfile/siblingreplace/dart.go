package siblingreplace

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func dartPatterns(src []byte) ([]string, error) {
	root, err := yamlRoot(src)
	if err != nil {
		return nil, err
	}
	var patterns []string
	if list := entry(root, "workspace"); list != nil {
		for _, item := range list.Content {
			patterns = append(patterns, item.Value)
		}
	}
	return patterns, nil
}

func parseDart(file string, src []byte) (member, error) {
	root, err := yamlRoot(src)
	if err != nil {
		return member{}, err
	}
	linked := entry(root, "resolution") != nil && entry(root, "resolution").Value == "workspace"
	overridden := map[string]bool{}
	if overrides := entry(root, "dependency_overrides"); overrides != nil {
		for idx := 0; idx+1 < len(overrides.Content); idx += 2 {
			overridden[overrides.Content[idx].Value] = entry(
				overrides.Content[idx+1],
				"path",
			) != nil
		}
	}
	mem := member{file: file}
	if name := entry(root, "name"); name != nil {
		mem.name = name.Value
	}
	for _, section := range []string{"dependencies", "dev_dependencies"} {
		deps := entry(root, section)
		for idx := 0; deps != nil && idx+1 < len(deps.Content); idx += 2 {
			key, value := deps.Content[idx], deps.Content[idx+1]
			isLocal := linked || overridden[key.Value] || entry(value, "path") != nil
			mem.deps = append(
				mem.deps,
				dependency{name: key.Value, line: key.Line, isLocal: isLocal},
			)
		}
	}
	return mem, nil
}

func yamlRoot(src []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	if len(doc.Content) == 0 {
		return &yaml.Node{}, nil
	}
	return doc.Content[0], nil
}

func entry(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for idx := 0; idx+1 < len(node.Content); idx += 2 {
		if node.Content[idx].Value == key {
			return node.Content[idx+1]
		}
	}
	return nil
}
