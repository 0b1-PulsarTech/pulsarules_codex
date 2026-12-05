package siblingreplace

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/textline"
)

func nodePatterns(src []byte) ([]string, error) {
	var doc struct {
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if err := json.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	var list []string
	if json.Unmarshal(doc.Workspaces, &list) == nil {
		return list, nil
	}
	var object struct {
		Packages []string `json:"packages"`
	}
	_ = json.Unmarshal(doc.Workspaces, &object)
	return object.Packages, nil
}

func parseNode(file string, src []byte) (member, error) {
	var doc struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(src, &doc); err != nil {
		return member{}, fmt.Errorf("parse json: %w", err)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(src, &sections); err != nil {
		return member{}, fmt.Errorf("parse json sections: %w", err)
	}
	mem := member{file: file, name: doc.Name}
	for _, section := range []string{
		"dependencies", "devDependencies", "optionalDependencies", "peerDependencies",
	} {
		var specs map[string]string
		_ = json.Unmarshal(sections[section], &specs)
		for _, name := range slices.Sorted(maps.Keys(specs)) {
			spec := specs[name]
			mem.deps = append(mem.deps, dependency{
				name:    name,
				line:    textline.After(src, `"`+section+`"`, `"`+name+`"`),
				isLocal: isNodeLink(spec),
			})
		}
	}
	return mem, nil
}

func isNodeLink(spec string) bool {
	// A wildcard range matches every member version, so npm links the workspace member.
	switch strings.TrimSpace(spec) {
	case "", "*", "x", "latest":
		return true
	}
	for _, protocol := range []string{"workspace:", "file:", "link:", "portal:"} {
		if strings.HasPrefix(spec, protocol) {
			return true
		}
	}
	return false
}
