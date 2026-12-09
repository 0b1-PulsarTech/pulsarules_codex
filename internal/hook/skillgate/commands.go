package skillgate

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func Runs(command string, pattern []string) bool {
	if len(pattern) == 0 {
		return false
	}
	for _, cmd := range shellcmd.Commands(command) {
		words := withoutAssignments(cmd.Words)
		if len(words) == 0 || path.Base(words[0]) != pattern[0] {
			continue
		}
		rest := words[1:]
		if pattern[0] == "git" {
			rest = withoutGitOptions(rest)
		}
		if len(rest) >= len(pattern)-1 && slices.Equal(rest[:len(pattern)-1], pattern[1:]) &&
			!harmless(pattern, rest[len(pattern)-1:]) {
			return true
		}
	}
	return false
}

func harmless(pattern, args []string) bool {
	if slices.ContainsFunc(args, func(arg string) bool {
		return slices.Contains([]string{"--help", "--abort", "--continue", "--quit"}, arg)
	}) {
		return true
	}
	if !slices.Equal(pattern, []string{"git", "reset"}) {
		return false
	}
	// A path after -- or a --staged form only unstages; it moves no commit.
	dashes := slices.Index(args, "--")
	return slices.Contains(args, "--staged") || (dashes >= 0 && dashes < len(args)-1)
}

func withoutGitOptions(words []string) []string {
	for len(words) > 0 && strings.HasPrefix(words[0], "-") {
		if slices.Contains(
			[]string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"},
			words[0],
		) {
			words = words[1:]
		}
		words = words[1:]
	}
	return words
}
