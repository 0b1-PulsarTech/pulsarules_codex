package dialect

import "encoding/json"

type antigravityEvent struct {
	ConversationID     string   `json:"conversationId"`
	WorkspacePaths     []string `json:"workspacePaths"`
	CWD                string   `json:"cwd"`
	LastUserInput      string   `json:"lastUserInput"`
	ContinuationActive bool     `json:"continuationActive"`
	HookEventName      string   `json:"hookEventName"`
	ToolCall           struct {
		Name string `json:"name"`
		Args struct {
			Path        string `json:"Path"`
			Content     string `json:"Content"`
			Target      string `json:"Target"`
			Replacement string `json:"Replacement"`
		} `json:"args"`
	} `json:"toolCall"`
}

type neutralEvent struct {
	SessionID      string       `json:"session_id,omitempty"`
	CWD            string       `json:"cwd,omitempty"`
	ToolName       string       `json:"tool_name,omitempty"`
	StopHookActive bool         `json:"stop_hook_active,omitempty"`
	Source         string       `json:"source,omitempty"`
	Prompt         string       `json:"prompt,omitempty"`
	PerCall        bool         `json:"per_call,omitempty"`
	ToolInput      *neutralArgs `json:"tool_input,omitempty"`

	LastAssistantMessage string `json:"last_assistant_message,omitempty"`
}

type neutralArgs struct {
	FilePath   string `json:"file_path,omitempty"`
	Content    string `json:"content,omitempty"`
	Command    string `json:"command,omitempty"`
	OldString  string `json:"old_string,omitempty"`
	NewString  string `json:"new_string,omitempty"`
	ReplaceAll bool   `json:"replace_all,omitempty"`
}

func Input(name string, payload []byte) []byte {
	var event neutralEvent
	switch name {
	case Antigravity:
		event = antigravityInput(payload)
	case Opencode:
		event = opencodeInput(payload)
	default:
		return payload
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return []byte("{}")
	}
	return encoded
}

func antigravityInput(payload []byte) neutralEvent {
	var raw antigravityEvent
	// A malformed payload degrades to an empty event, which every handler treats as nothing to do.
	_ = json.Unmarshal(payload, &raw)
	event := neutralEvent{
		SessionID: raw.ConversationID, CWD: raw.CWD, Prompt: raw.LastUserInput,
		PerCall:        raw.HookEventName == "PreInvocation",
		StopHookActive: raw.ContinuationActive, ToolName: toolName(raw.ToolCall.Name),
	}
	if event.CWD == "" && len(raw.WorkspacePaths) > 0 {
		event.CWD = raw.WorkspacePaths[0]
	}
	args := raw.ToolCall.Args
	if args.Path != "" {
		event.ToolInput = &neutralArgs{
			FilePath: args.Path, Content: args.Content,
			OldString: args.Target, NewString: args.Replacement,
		}
	}
	return event
}

func toolName(host string) string {
	switch host {
	case "write_file":
		return "Write"
	case "edit_file":
		return "Edit"
	default:
		return host
	}
}
