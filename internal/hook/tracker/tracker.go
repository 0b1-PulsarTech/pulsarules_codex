package tracker

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

const Briefing = "get_briefing"

func WriteTools() []string {
	return []string{"add_comment", "create_issue", "link_issues", "update_issue"}
}

func IsWrite(toolName string) bool {
	return slices.ContainsFunc(WriteTools(), func(suffix string) bool {
		return strings.HasSuffix(toolName, suffix)
	})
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

func IsOwnerAsk(command string) bool {
	return slices.ContainsFunc(shellcmd.Segments(command), func(tokens []string) bool {
		verb := orcaBotVerb(tokens)
		return slices.Equal(verb, []string{"item", "set"}) && slices.ContainsFunc(tokens, isAskFlag)
	})
}

func IsOwnerWrite(command string) bool {
	writes := [][]string{
		{"item", "add"},
		{"item", "set"},
		{"item", "comment"},
		{"item", "done"},
		{"item", "cancel"},
		{"reply"},
		{"post"},
	}
	return slices.ContainsFunc(shellcmd.Segments(command), func(tokens []string) bool {
		verb := orcaBotVerb(tokens)
		return slices.ContainsFunc(
			writes,
			func(write []string) bool { return slices.Equal(verb, write) },
		)
	})
}

func isAskFlag(token string) bool {
	return token == "--ask" || strings.HasPrefix(token, "--ask=")
}

func orcaBotVerb(tokens []string) []string {
	words := shellcmd.Effective(tokens)
	if len(words) < 2 || path.Base(words[0]) != "orca" || words[1] != "bot" {
		return nil
	}
	args := words[2:]
	span := min(len(args), 1)
	if len(args) > 1 && args[0] == "item" {
		span = 2
	}
	return args[:span]
}
