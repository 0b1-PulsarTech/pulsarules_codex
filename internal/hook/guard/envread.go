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
		return made.OutputMode == "content" && (isEnvFile(made.Path) || isEnvFile(made.Glob))
	case "Bash":
		return slices.ContainsFunc(shellcmd.Commands(made.Command), printsEnvFile)
	default:
		return false
	}
}

func isEnvFile(name string) bool {
	base := strings.ToLower(path.Base(filepath.ToSlash(name)))
	// A trailing wildcard or the parenthesis of a `<(cat .env)` still names the file.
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
		"diff",
		"comm",
		"paste",
		"column",
		"fold",
		"rev":
		return operands(args), true
	case "cut":
		return operands(args), !cutsNames(args)
	case "sed", "gsed":
		isInPlace := slices.ContainsFunc(args, func(arg string) bool {
			return strings.HasPrefix(arg, "-i") || strings.HasPrefix(arg, "--in-place")
		})
		return afterScript(args, "-e", "-f"), !isInPlace
	case "awk", "gawk", "mawk", "jq", "yq":
		return afterScript(args, "-f"), true
	case "grep", "egrep", "fgrep", "zgrep", "rg", "ag":
		files = afterScript(withoutExcluded(args), "-e", "-f")
		return slices.Concat(files, globs(args)), !hidesLines(args)
	default:
		return nil, false
	}
}

func operands(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(arg string) bool {
		return strings.HasPrefix(arg, "-")
	})
}

func afterScript(args []string, scriptFlags ...string) []string {
	files := operands(args)
	isNamed := slices.ContainsFunc(args, func(arg string) bool {
		return slices.Contains(scriptFlags, arg)
	})
	if isNamed || len(files) == 0 {
		return files
	}
	return files[1:]
}

func withoutExcluded(args []string) []string {
	var kept []string
	for idx := 0; idx < len(args); idx++ {
		switch args[idx] {
		case "--exclude", "--exclude-dir", "--exclude-from":
			idx++
		default:
			kept = append(kept, args[idx])
		}
	}
	return kept
}

func globs(args []string) []string {
	var found []string
	for idx, arg := range args {
		if (arg == "-g" || arg == "--glob" || arg == "--include") && idx+1 < len(args) {
			found = append(found, args[idx+1])
		}
		for _, flag := range []string{"--glob=", "--include="} {
			if value, isSet := strings.CutPrefix(arg, flag); isSet {
				found = append(found, value)
			}
		}
	}
	return found
}

func hidesLines(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		switch arg {
		case "--quiet", "--silent", "--count", "--files-with-matches":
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
