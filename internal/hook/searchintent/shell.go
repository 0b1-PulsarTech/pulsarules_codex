package searchintent

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func shellSearches(command, cwd string) []search {
	var (
		searches []search
		saved    []string
	)
	for _, cmd := range shellcmd.Commands(command) {
		words, opens, closes := unparen(withoutRedirects(cmd.Words))
		for range opens {
			saved = append(saved, cwd)
		}
		if one, ok := searchIn(words, cmd.Piped, &cwd); ok {
			searches = append(searches, one)
		}
		for range min(closes, len(saved)) {
			cwd, saved = saved[len(saved)-1], saved[:len(saved)-1]
		}
	}
	return searches
}

func searchIn(words []string, piped bool, cwd *string) (search, bool) {
	if len(words) == 0 || doubtful(words) {
		return search{}, false
	}
	if words[0] == "cd" {
		*cwd = changeDir(*cwd, words[1:])
		return search{}, false
	}
	one, ok := searchOf(words)
	if ok {
		one.piped, one.cwd = piped, *cwd
	}
	return one, ok
}

func unparen(words []string) (rest []string, opens, closes int) {
	rest = slices.Clone(words)
	for len(rest) > 0 && strings.HasPrefix(rest[0], "(") {
		opens++
		rest[0] = rest[0][1:]
		if rest[0] == "" {
			rest = rest[1:]
		}
	}
	for len(rest) > 0 && strings.HasSuffix(rest[len(rest)-1], ")") {
		closes++
		last := len(rest) - 1
		rest[last] = strings.TrimSuffix(rest[last], ")")
		if rest[last] == "" {
			rest = rest[:last]
		}
	}
	return rest, opens, closes
}

func changeDir(cwd string, args []string) string {
	if len(args) != 1 {
		return cwd
	}
	target := args[0]
	if home, err := os.UserHomeDir(); err == nil &&
		(target == "~" || strings.HasPrefix(target, "~/")) {
		target = filepath.Join(home, target[1:])
	}
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(cwd, target)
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
