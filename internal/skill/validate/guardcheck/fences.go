package guardcheck

import "strings"

func fencedBlocks(text string) []string {
	const fenceMark = "```"

	var (
		blocks []string
		start  = -1
	)
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case start < 0 && strings.HasPrefix(trimmed, fenceMark):
			start = index + 1
		case start >= 0 && trimmed == fenceMark:
			blocks = append(blocks, strings.Join(lines[start:index], "\n"))
			start = -1
		}
	}
	return blocks
}
