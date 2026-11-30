package tracker

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func IsWrite(toolName string) bool {
	return strings.HasSuffix(toolName, "update_issue") || strings.HasSuffix(toolName, "add_comment")
}

func IsCommit(command string) bool {
	return slices.ContainsFunc(shellcmd.Segments(command), func(tokens []string) bool {
		return gitSubcommand(tokens) == "commit"
	})
}

func gitSubcommand(tokens []string) string {
	if len(tokens) == 0 || path.Base(tokens[0]) != "git" {
		return ""
	}
	valued := []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"}
	rest := tokens[1:]
	for idx := 0; idx < len(rest); idx++ {
		token := rest[idx]
		switch {
		case slices.Contains(valued, token):
			idx++
		case strings.HasPrefix(token, "-"):
		default:
			return token
		}
	}
	return ""
}
