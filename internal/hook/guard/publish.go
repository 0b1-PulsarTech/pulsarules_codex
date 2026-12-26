package guard

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func (made call) publishes() bool {
	return made.Tool == "Bash" &&
		slices.ContainsFunc(shellcmd.Commands(made.Command), func(cmd shellcmd.Command) bool {
			return isPublication(shellcmd.Effective(cmd.Words))
		})
}

// simplification: knows the common publishing commands by name; a script, a task target or an MCP
// tool that publishes passes. Upgrade path: a configured list of commands and tools.
func isPublication(words []string) bool {
	if len(words) == 0 || rehearses(words) {
		return false
	}
	if args, isGit := shellcmd.GitArgs(words); isGit {
		return first(args) == "push" && !slices.Contains(args, "-n")
	}
	verbs := operands(words[1:])
	switch path.Base(words[0]) {
	case "gh", "glab":
		return changesForge(verbs) || first(verbs) == "api" && sendsBody(words)
	case "npm", "pnpm", "yarn", "bun", "cargo", "poetry", "uv", "flit", "dart", "flutter":
		return publishesPackage(words[1:])
	case "gem", "helm":
		return first(verbs) == "push"
	case "docker", "podman", "nerdctl":
		return pushesImage(verbs)
	case "twine":
		return first(verbs) == "upload"
	default:
		return false
	}
}

func publishesPackage(args []string) bool {
	others := []string{
		"add", "bench", "build", "check", "clippy", "create", "dlx", "doc", "exec", "explain",
		"export", "global", "help", "info", "init", "install", "list", "lock", "ls", "new",
		"nextest", "remove", "run", "search", "show", "start", "sync", "t", "test", "tool",
		"tree", "uninstall", "update", "upgrade", "view", "why", "x",
	}
	folders := []string{"-C", "--cwd", "--dir", "--directory", "--prefix", "--project"}
	at := slices.Index(args, "publish")
	for idx := range max(at, 0) {
		// A folder may carry the name of a verb.
		isFolder := idx > 0 && slices.Contains(folders, args[idx-1])
		if !isFolder && slices.Contains(others, args[idx]) {
			return false
		}
	}
	return at >= 0
}

func pushesImage(verbs []string) bool {
	if slices.Contains([]string{"image", "manifest"}, first(verbs)) {
		return first(verbs[1:]) == "push"
	}
	return first(verbs) == "push"
}

func rehearses(words []string) bool {
	return slices.ContainsFunc(words, func(word string) bool {
		return word == "--dry-run" || word == "--help"
	})
}

func changesForge(verbs []string) bool {
	groups := []string{
		"pr", "mr", "issue", "release", "repo", "gist", "workflow", "run", "label", "secret",
		"variable", "project", "cache",
	}
	actions := []string{
		"archive", "cancel", "close", "comment", "create", "delete", "disable", "edit", "enable",
		"fork", "lock", "merge", "note", "ready", "remove", "rename", "reopen", "rerun", "review",
		"run", "set", "transfer", "unarchive", "unlock", "update-branch", "upload",
	}
	at := slices.IndexFunc(verbs, func(verb string) bool { return slices.Contains(groups, verb) })
	// `gh -R owner/name pr create` leaves the repository ahead of the group.
	return (at == 0 || at == 1) && slices.Contains(actions, first(verbs[at+1:]))
}

func sendsBody(words []string) bool {
	if slices.Contains(words, "graphql") {
		return strings.Contains(strings.Join(words, " "), "mutation")
	}
	for idx, word := range words {
		switch word {
		case "-f", "-F", "--field", "--raw-field", "--input":
			return !slices.Contains(words, "GET")
		case "-X", "--method":
			return idx+1 < len(words) && words[idx+1] != "GET"
		case "-XPOST", "-XPUT", "-XPATCH", "-XDELETE",
			"--method=POST", "--method=PUT", "--method=PATCH", "--method=DELETE":
			return true
		}
	}
	return false
}
