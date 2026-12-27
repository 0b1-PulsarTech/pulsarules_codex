package shellcmd

import (
	"path"
	"slices"
	"strings"
)

// simplification: knows the common wrappers by name and the options that take a value; an unknown
// wrapper is returned as the command. Upgrade path: a per-wrapper option table from the tool's help.
func Effective(words []string) []string {
	for len(words) > 0 {
		if open := strings.TrimLeft(words[0], "("); open != words[0] {
			words = openSubshell(open, words[1:])
			continue
		}
		head := path.Base(words[0])
		switch {
		case isAssignment(words[0]), isLeadKeyword(head):
			words = words[1:]
		case isBareKeyword(head):
			return nil
		default:
			rest, wrapped := unwrapWrapper(head, words[1:])
			if !wrapped {
				return words
			}
			words = rest
		}
	}
	return nil
}

func openSubshell(first string, rest []string) []string {
	if first == "" {
		return rest
	}
	return slices.Concat([]string{first}, rest)
}

func isLeadKeyword(word string) bool {
	switch word {
	case "if", "elif", "then", "else", "do", "while", "until", "!", "{", "}", "time":
		return true
	}
	return false
}

func isBareKeyword(word string) bool {
	switch word {
	case "for", "select", "case", "esac", "done", "fi", "in":
		return true
	}
	return false
}

func isAssignment(word string) bool {
	name, _, found := strings.Cut(word, "=")
	if !found || name == "" {
		return false
	}
	for idx, char := range name {
		isLetter := char == '_' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
		if !isLetter && (idx == 0 || char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func unwrapWrapper(head string, args []string) (rest []string, wrapped bool) {
	switch head {
	case "timeout":
		return skipOptions(args, "-s", "-k", "--signal", "--kill-after", "--foreground"), true
	case "env":
		return skipOptions(args, "-u", "-C", "-S", "--unset", "--chdir"), true
	case "xargs":
		return skipOptions(args, "-n", "-I", "-L", "-P", "-d", "-E", "-s", "-a", "-J"), true
	case "nice":
		return skipOptions(args, "-n", "--adjustment"), true
	case "systemd-run":
		return skipOptions(args, "-p", "-u", "-E", "-H", "-M", "--unit", "--property", "--setenv",
			"--slice", "--description", "--working-directory", "--uid", "--gid", "--nice"), true
	case "rtk":
		if len(args) > 0 && args[0] == "proxy" {
			return args[1:], true
		}
		return args, true
	case "capped.sh":
		return skipOptions(args), true
	default:
		return unwrapRunner(head, args)
	}
}

func skipOptions(args []string, valued ...string) []string {
	idx := 0
	for idx < len(args) {
		arg := args[idx]
		switch {
		case slices.Contains(valued, arg):
			idx += 2
		case strings.HasPrefix(arg, "-") && arg != "-":
			idx++
		case isQuantity(arg) || isAssignment(arg):
			idx++
		default:
			return args[idx:]
		}
	}
	return nil
}

func isQuantity(word string) bool {
	if word == "" {
		return false
	}
	for idx, char := range word {
		if char < '0' || char > '9' {
			return idx == len(word)-1 && strings.ContainsRune("smhdkKMG", char) && idx > 0
		}
	}
	return true
}
