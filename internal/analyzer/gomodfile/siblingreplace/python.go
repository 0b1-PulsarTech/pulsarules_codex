package siblingreplace

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/textline"
)

type pyproject struct {
	Project struct {
		Name         string   `toml:"name"`
		Dependencies []string `toml:"dependencies"`
	} `toml:"project"`
	Tool struct {
		UV struct {
			Sources   map[string]map[string]any `toml:"sources"`
			Workspace struct {
				Members []string `toml:"members"`
			} `toml:"workspace"`
		} `toml:"uv"`
	} `toml:"tool"`
}

func pythonPatterns(src []byte) ([]string, error) {
	var doc pyproject
	if _, err := toml.Decode(string(src), &doc); err != nil {
		return nil, fmt.Errorf("parse toml: %w", err)
	}
	return doc.Tool.UV.Workspace.Members, nil
}

func parsePython(file string, src []byte) (member, error) {
	var doc pyproject
	if _, err := toml.Decode(string(src), &doc); err != nil {
		return member{}, fmt.Errorf("parse toml: %w", err)
	}
	mem := member{file: file, name: pythonName(doc.Project.Name)}
	for _, requirement := range doc.Project.Dependencies {
		name := pythonName(requirement)
		source := doc.Tool.UV.Sources[name]
		_, isPath := source["path"]
		_, isWorkspace := source["workspace"]
		mem.deps = append(mem.deps, dependency{
			name:    name,
			line:    textline.After(src, "dependencies", requirement),
			isLocal: isPath || isWorkspace,
		})
	}
	return mem, nil
}

func pythonName(requirement string) string {
	end := strings.IndexFunc(requirement, func(char rune) bool {
		isName := char == '-' || char == '_' || char == '.' ||
			(char >= '0' && char <= '9') || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
		return !isName
	})
	if end < 0 {
		end = len(requirement)
	}
	return strings.NewReplacer("_", "-", ".", "-").Replace(strings.ToLower(requirement[:end]))
}
