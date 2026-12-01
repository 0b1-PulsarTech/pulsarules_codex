package searchintent

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func shellSearches(command, cwd string) []search {
	var searches []search
	for _, cmd := range shellcmd.Commands(command) {
		words := withoutRedirects(cmd.Words)
		if len(words) == 0 || doubtful(words) {
			continue
		}
		if words[0] == "cd" {
			cwd = changeDir(cwd, words[1:])
			continue
		}
		if one, ok := searchOf(words); ok {
			one.piped, one.cwd = cmd.Piped, cwd
			searches = append(searches, one)
		}
	}
	return searches
}

func changeDir(cwd string, args []string) string {
	if len(args) != 1 {
		return cwd
	}
	if filepath.IsAbs(args[0]) {
		return args[0]
	}
	return filepath.Join(cwd, args[0])
}

func doubtful(words []string) bool {
	for _, word := range words {
		if strings.ContainsAny(word, "$`") {
			return true
		}
	}
	return false
}

func searchOf(words []string) (search, bool) {
	name := path.Base(words[0])
	switch {
	case name == "grep" || name == "egrep" || name == "fgrep" || name == "rg" || name == "ag":
		return parseGrep(words[1:])
	case name == "git" && len(words) > 1 && words[1] == "grep":
		return parseGitGrep(words[2:])
	case name == "find":
		return parseFind(words[1:]), true
	default:
		return search{}, false
	}
}

func withoutRedirects(words []string) []string {
	kept := make([]string, 0, len(words))
	for idx := 0; idx < len(words); idx++ {
		operator, isRedirect := redirectOperator(words[idx])
		if !isRedirect {
			kept = append(kept, words[idx])
			continue
		}
		if operator == words[idx] {
			idx++
		}
	}
	return kept
}

func redirectOperator(word string) (string, bool) {
	rest := strings.TrimLeft(word, "0123456789")
	for _, prefix := range []string{"&>>", "&>", ">>", ">", "<"} {
		if strings.HasPrefix(rest, prefix) {
			return rest[:len(prefix)], true
		}
	}
	return "", false
}
