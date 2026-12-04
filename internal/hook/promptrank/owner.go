package promptrank

import "strings"

func OwnerText(prompt string) string {
	const systemNotice = "[SYSTEM NOTIFICATION - NOT USER INPUT]"
	if strings.Contains(prompt, systemNotice) {
		return ""
	}
	wrapperTags := []string{
		"agent-message", "task-notification", "cross-session-message", "system-reminder",
	}
	for _, tag := range wrapperTags {
		prompt = stripBlocks(prompt, tag)
	}
	return strings.TrimSpace(prompt)
}

func stripBlocks(text, tag string) string {
	var kept strings.Builder
	for {
		start := openTag(text, tag)
		if start < 0 {
			kept.WriteString(text)
			return kept.String()
		}
		kept.WriteString(text[:start])
		closeAt := strings.Index(text[start:], "</"+tag+">")
		if closeAt < 0 {
			return kept.String()
		}
		text = text[start+closeAt+len("</"+tag+">"):]
	}
}

func openTag(text, tag string) int {
	from := 0
	for {
		idx := strings.Index(text[from:], "<"+tag)
		if idx < 0 {
			return -1
		}
		idx += from
		next := idx + 1 + len(tag)
		if next >= len(text) || text[next] == '>' || text[next] == ' ' || text[next] == '\n' {
			return idx
		}
		from = next
	}
}
