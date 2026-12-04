package transcript

import (
	"encoding/json"
	"strings"
)

type codexPayload struct {
	Type      string `json:"type"`
	Role      string `json:"role"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
	Input     string `json:"input"`
	Content   []struct {
		Text string `json:"text"`
	} `json:"content"`
	Summary []struct {
		Text string `json:"text"`
	} `json:"summary"`
}

func (col *collector) codex(rec record) {
	if rec.Type != "response_item" {
		return
	}
	var payload codexPayload
	if json.Unmarshal(rec.Payload, &payload) != nil {
		return
	}
	switch payload.Type {
	case "message":
		col.codexMessage(payload)
	case "reasoning":
		for _, part := range payload.Summary {
			col.thinking(part.Text)
		}
	case "function_call", "custom_tool_call":
		col.tool(payload.Name)
		col.codexPaths(payload)
	}
}

func (col *collector) codexMessage(payload codexPayload) {
	role := Role(payload.Role)
	if role != RoleUser && role != RoleAssistant {
		return
	}
	for _, part := range payload.Content {
		col.turn(role, part.Text)
	}
}

func (col *collector) codexPaths(payload codexPayload) {
	patchMarkers := []string{"*** Update File: ", "*** Add File: ", "*** Delete File: "}
	var args struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
	}
	if json.Unmarshal([]byte(payload.Arguments), &args) == nil {
		col.path(args.FilePath)
		col.path(args.Path)
	}
	for line := range strings.SplitSeq(payload.Input, "\n") {
		for _, marker := range patchMarkers {
			if rest, found := strings.CutPrefix(line, marker); found {
				col.path(strings.TrimSpace(rest))
			}
		}
	}
}
