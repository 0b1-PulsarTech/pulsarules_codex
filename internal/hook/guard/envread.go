package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

func (made call) readsEnvFile() bool {
	switch made.Tool {
	case "Read":
		return isEnvFile(made.FilePath)
	case "Grep":
		// The other output modes name files and counts, never a line of the file.
		return made.OutputMode == "content" &&
			(isEnvFile(made.Path) || !strings.HasPrefix(made.Glob, "!") && isEnvFile(made.Glob))
	case "Bash":
		return slices.ContainsFunc(made.commands(), printsEnvFile)
	default:
		return false
	}
}

func isEnvFile(name string) bool {
	base := strings.ToLower(path.Base(filepath.ToSlash(name)))
	// A trailing wildcard or the parenthesis of a `(cat .env)` still names the file.
	suffix, found := strings.CutPrefix(strings.TrimRight(base, "*?)"), ".env")
	if !found || (suffix != "" && suffix[0] != '.') {
		return false
	}
	templates := []string{"example", "sample", "template", "dist"}
	return !slices.Contains(templates, suffix[strings.LastIndexByte(suffix, '.')+1:])
}

// simplification: judges the common printing commands by name; an interpreter, `bash -c`, `git show`
// or a copy under another name passes. Upgrade path: a sandbox that denies the file itself.
func printsEnvFile(cmd shellcmd.Command) bool {
	words := shellcmd.Effective(cmd.Words)
	if len(words) == 0 {
		return false
	}
	name, args := path.Base(words[0]), words[1:]
	if wrappers := cmd.Words[:len(cmd.Words)-len(words)]; slices.Contains(wrappers, "rtk") &&
		name == "read" {
		// Alone, `read` is the shell builtin and prints nothing.
		name = "cat"
	}
	files, isPrinting := printed(name, args)
	if !isPrinting {
		return false
	}
	for _, redirect := range cmd.Redirects {
		if redirect.Op == "<" || redirect.Op == "0<" {
			files = append(files, redirect.Target)
		}
	}
	return slices.ContainsFunc(files, isEnvFile)
}

func printed(name string, args []string) (files []string, isPrinting bool) {
	switch name {
	case "cat",
		"tac",
		"nl",
		"head",
		"tail",
		"less",
		"more",
		"bat",
		"batcat",
		"strings",
		"xxd",
		"od",
		"hexdump",
		"base64",
		"sort",
		"uniq",
		"tr",
		"comm",
		"paste",
		"column",
		"fold",
		"rev":
		return operands(args), true
	case "diff":
		return diffFlags().parse(args).operands, true
	case "cut":
		return operands(args), !cutsNames(args)
	case "sed", "gsed":
		isInPlace := slices.ContainsFunc(args, func(arg string) bool {
			return strings.HasPrefix(arg, "-i") || strings.HasPrefix(arg, "--in-place")
		})
		return sedFlags().parse(args).files(), !isInPlace
	case "awk", "gawk", "mawk":
		return awkFlags().parse(args).files(), true
	case "jq":
		return jqFlags().parse(args).files(), true
	case "yq":
		return yqFlags().parse(withoutVerb(args)).files(), true
	case "grep", "egrep", "fgrep", "zgrep":
		return grepFlags().parse(args).files(), !hidesLines(args)
	case "rg":
		return rgFlags().parse(args).files(), !hidesLines(args)
	case "ag":
		return agFlags().parse(args).files(), !hidesLines(args)
	default:
		return nil, false
	}
}

func hidesLines(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		switch arg {
		case "--quiet", "--silent", "--count", "--files-with-matches", "--files":
			return true
		}
		isCluster := len(arg) > 1 && arg[0] == '-' && arg[1] != '-'
		return isCluster && strings.Trim(arg[1:], "EFGHPRilnqrsvwxch") == "" &&
			strings.ContainsAny(arg, "qcl")
	})
}

func cutsNames(args []string) bool {
	joined := " " + strings.Join(args, " ") + " "
	isFirstField := strings.Contains(joined, " -f1 ") || strings.Contains(joined, " -f 1 ")
	return isFirstField && (strings.Contains(joined, " -d= ") || strings.Contains(joined, " -d = "))
}
