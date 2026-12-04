package transcript

import "encoding/json"

type claudeMessage struct {
	Content json.RawMessage `json:"content"`
}

type claudeBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Thinking string `json:"thinking"`
	Name     string `json:"name"`
	Input    struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
	} `json:"input"`
}

func (col *collector) claude(rec record) {
	role := Role(rec.Type)
	if role != RoleUser && role != RoleAssistant {
		return
	}
	if rec.IsCompactSummary {
		col.reset()
		return
	}
	var msg claudeMessage
	if json.Unmarshal(rec.Message, &msg) != nil {
		return
	}
	var text string
	if json.Unmarshal(msg.Content, &text) == nil {
		col.turn(role, text)
		return
	}
	var blocks []claudeBlock
	if json.Unmarshal(msg.Content, &blocks) != nil {
		return
	}
	for _, block := range blocks {
		col.claudeBlock(role, block)
	}
}

func (col *collector) claudeBlock(role Role, block claudeBlock) {
	switch block.Type {
	case "text":
		col.turn(role, block.Text)
	case "thinking":
		col.thinking(block.Thinking)
	case "tool_use":
		col.tool(block.Name)
		col.path(block.Input.FilePath)
		col.path(block.Input.Path)
	}
}
