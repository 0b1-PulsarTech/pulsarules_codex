package dialect

import (
	"encoding/json"
	"path/filepath"
)

type opencodeEvent struct {
	SessionID            string `json:"session_id"`
	CWD                  string `json:"cwd"`
	Source               string `json:"source"`
	Prompt               string `json:"prompt"`
	LastAssistantMessage string `json:"last_assistant_message"`
	ToolName             string `json:"tool_name"`
	ToolInput            struct {
		Path       string `json:"path"`
		Content    string `json:"content"`
		OldString  string `json:"oldString"`
		NewString  string `json:"newString"`
		ReplaceAll bool   `json:"replaceAll"`
		PatchText  string `json:"patchText"`
	} `json:"tool_input"`
}

func opencodeInput(payload []byte) neutralEvent {
	var raw opencodeEvent
	// A malformed payload degrades to an empty event, which every handler treats as nothing to do.
	_ = json.Unmarshal(payload, &raw)
	event := neutralEvent{
		SessionID: raw.SessionID, CWD: raw.CWD, Source: raw.Source, Prompt: raw.Prompt,
		LastAssistantMessage: raw.LastAssistantMessage, ToolName: opencodeTool(raw.ToolName),
	}
	args := raw.ToolInput
	if args.Path == "" && args.PatchText == "" {
		return event
	}
	if args.Path != "" && !filepath.IsAbs(args.Path) {
		args.Path = filepath.Join(raw.CWD, args.Path)
	}
	event.ToolInput = &neutralArgs{
		FilePath: args.Path, Content: args.Content, Command: args.PatchText,
		OldString: args.OldString, NewString: args.NewString, ReplaceAll: args.ReplaceAll,
	}
	return event
}

func opencodeTool(host string) string {
	switch host {
	case "write":
		return "Write"
	case "edit":
		return "Edit"
	case "patch":
		return "apply_patch"
	default:
		return host
	}
}

func SendsPatches(name string) bool { return name == Codex || name == Opencode }

func ReadsRulesFile(name string) bool {
	return name == Codex || name == Antigravity || name == Opencode
}
