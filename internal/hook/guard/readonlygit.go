package guard

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func (made call) changesGitState() bool {
	return made.Tool == "Bash" &&
		slices.ContainsFunc(shellcmd.Commands(made.Command), func(cmd shellcmd.Command) bool {
			args, isGit := shellcmd.GitArgs(shellcmd.Effective(cmd.Words))
			return isGit && !onlyReads(args)
		})
}

func onlyReads(args []string) bool {
	if len(args) == 0 {
		return true
	}
	rest := args[1:]
	verbs := map[string][]string{
		"remote": {
			"",
			"-v",
			"--verbose",
			"show",
			"get-url",
		},
		"submodule": {"", "status", "summary"},
		"notes":     {"", "list", "show"},
		"stash":     {"list", "show"},
		"worktree":  {"list"},
		"bisect":    {"log", "view", "visualize"},
	}
	if reading, hasVerbs := verbs[args[0]]; hasVerbs {
		return slices.Contains(reading, first(rest))
	}
	switch args[0] {
	case "annotate", "blame", "cat-file", "check-attr", "check-ignore", "cherry", "count-objects",
		"describe", "diff", "diff-files", "diff-index", "diff-tree", "for-each-ref", "grep", "help",
		"log", "ls-files", "ls-remote", "ls-tree", "merge-base", "merge-tree", "name-rev",
		"range-diff", "rev-list", "rev-parse", "shortlog", "show", "show-branch", "show-ref",
		"status", "var", "verify-commit", "verify-tag", "version", "whatchanged":
		return true
	case "branch":
		return listsRefs(rest, "arvq")
	case "tag":
		return listsRefs(rest, "n0123456789")
	case "config":
		return readsConfig(rest)
	case "reflog":
		return !slices.Contains([]string{"expire", "delete", "drop", "write"}, first(rest))
	case "symbolic-ref":
		return !slices.Contains(rest, "-d") && !slices.Contains(rest, "--delete") &&
			len(operands(rest)) < 2
	default:
		// An unknown subcommand may be an alias of a writing one.
		return false
	}
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func listsRefs(args []string, display string) bool {
	queries := []string{
		"-l", "--list", "--contains", "--no-contains", "--merged", "--no-merged", "--points-at",
		"--show-current",
	}
	isDisplay := true
	for _, arg := range args {
		name, _, _ := strings.Cut(arg, "=")
		if slices.Contains(queries, name) {
			return true
		}
		isCluster := len(arg) > 1 && arg[0] == '-' && strings.Trim(arg[1:], display) == ""
		isDisplay = isDisplay && (isCluster || slices.Contains([]string{
			"--all", "--remotes", "--verbose", "--sort", "--format", "--color", "--no-color",
			"--column", "--no-column", "--ignore-case",
		}, name))
	}
	return isDisplay
}

func readsConfig(args []string) bool {
	isQuery := slices.ContainsFunc(args, func(arg string) bool {
		return arg == "-l" || arg == "--list" || strings.HasPrefix(arg, "--get")
	})
	writes := []string{
		"--unset", "--unset-all", "--add", "--replace-all", "--rename-section", "--remove-section",
		"-e", "--edit", "edit", "set", "unset", "rename-section", "remove-section",
	}
	if isQuery || slices.Contains([]string{"get", "list"}, first(args)) {
		return true
	}
	return len(operands(args)) < 2 &&
		!slices.ContainsFunc(args, func(arg string) bool { return slices.Contains(writes, arg) })
}
