package transcript

import (
	"encoding/json"
	"strings"
)

type block struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func userText(content json.RawMessage) (string, bool) {
	var plain string
	if err := json.Unmarshal(content, &plain); err == nil {
		return keep(plain)
	}
	var blocks []block
	if err := json.Unmarshal(content, &blocks); err != nil {
		return "", false
	}
	parts := make([]string, 0, len(blocks))
	for _, item := range blocks {
		if item.Type == "tool_result" {
			return "", false
		}
		if text, ok := keep(item.Text); item.Type == "text" && ok {
			parts = append(parts, text)
		}
	}
	joined := strings.Join(parts, "\n")
	return joined, joined != ""
}

func keep(raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	// Tags, hook output and interrupt markers open with a bracket; real prompts do not.
	if text == "" || text[0] == '<' || text[0] == '[' {
		return "", false
	}
	return text, true
}
