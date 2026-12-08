package transcript

import (
	"slices"
	"strings"
)

func isMachineText(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "<") || strings.HasPrefix(trimmed, "[")
}

func (tail Tail) LastText(role Role) string {
	for _, turn := range slices.Backward(tail.Turns) {
		if turn.Role == role && (role != RoleUser || !isMachineText(turn.Text)) {
			return turn.Text
		}
	}
	return ""
}
