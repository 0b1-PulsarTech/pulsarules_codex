package skillgate

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const skillTool = "Skill"

type Agents struct {
	ProjectDir string
	Home       string
}

type agentTools struct {
	Tools      toolList `yaml:"tools"`
	Disallowed toolList `yaml:"disallowedTools"`
	Skills     toolList `yaml:"skills"`
	Model      string   `yaml:"model"`
	listed     bool
}

type toolList []string

func (list *toolList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.SequenceNode {
		var items []string
		if err := node.Decode(&items); err != nil {
			return err //nolint:wrapcheck // yaml reports the node position itself.
		}
		*list = items
		return nil
	}
	for item := range strings.SplitSeq(node.Value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			*list = append(*list, trimmed)
		}
	}
	return nil
}

func (agents Agents) HasSkillTool(agentID, agentType string) bool {
	if agentID == "" {
		return true
	}
	body, found := agents.file(agentType)
	if !found {
		return agentType == "general-purpose"
	}
	tools, ok := frontmatterTools(body)
	return ok && (!tools.listed || slices.Contains(tools.Tools, skillTool)) &&
		!slices.Contains(tools.Disallowed, skillTool)
}

func (agents Agents) IsReadOnly(agentID, agentType string) bool {
	if agentID == "" {
		return false
	}
	body, found := agents.file(agentType)
	if !found {
		return agentType == "Explore" || agentType == "Plan"
	}
	tools, ok := frontmatterTools(body)
	return ok && (slices.Contains(tools.Disallowed, "Edit") ||
		tools.listed && !slices.ContainsFunc(tools.Tools, func(tool string) bool {
			return tool == "Edit" || tool == "Write" || tool == "*"
		}))
}

func (agents Agents) PinsModel(agentType string) bool {
	body, found := agents.file(agentType)
	if !found {
		return false
	}
	tools, _ := frontmatterTools(body)
	return tools.Model != "" && tools.Model != "inherit"
}

func (agents Agents) Preloaded(agentID, agentType string) []string {
	if agentID == "" {
		return nil
	}
	body, found := agents.file(agentType)
	if !found {
		return nil
	}
	tools, _ := frontmatterTools(body)
	return tools.Skills
}

func (agents Agents) file(agentType string) ([]byte, bool) {
	// A deny the agent cannot act on would only stall it, so every unknown fails open.
	if agentType == "" || strings.ContainsAny(agentType, `/\:.`) {
		return nil, false
	}
	for _, root := range []string{agents.ProjectDir, agents.Home} {
		if root == "" {
			continue
		}
		body, err := disk.ReadOptional(filepath.Join(root, ".claude", "agents", agentType+".md"))
		if err == nil && body != nil {
			return body, true
		}
	}
	return nil, false
}

func frontmatterTools(body []byte) (agentTools, bool) {
	rest, found := bytes.CutPrefix(body, []byte("---\n"))
	if !found {
		return agentTools{}, true
	}
	head, _, found := bytes.Cut(rest, []byte("\n---"))
	if !found {
		return agentTools{}, false
	}
	var tools agentTools
	var keys map[string]any
	if yaml.Unmarshal(head, &tools) != nil || yaml.Unmarshal(head, &keys) != nil {
		return agentTools{}, false
	}
	_, tools.listed = keys["tools"]
	return tools, true
}
