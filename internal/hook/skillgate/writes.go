package skillgate

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

// simplification: nothing after a cd is read, and a target behind ~ or a variable is skipped,
// so both fail open. Upgrade path: track the working directory and expand the home directory.
func Targets(command, cwd string) []string {
	var targets []string
	for _, cmd := range shellcmd.Commands(command) {
		args := withoutAssignments(cmd.Words)
		if len(args) > 0 && args[0] == "cd" {
			break
		}
		for _, redirect := range cmd.Redirects {
			if redirect.Writes() && redirect.Target != "" {
				targets = append(targets, redirect.Target)
			}
		}
		if len(args) > 0 {
			targets = append(targets, toolTargets(path.Base(args[0]), args[1:])...)
		}
	}
	resolved := make([]string, 0, len(targets))
	for _, target := range targets {
		if strings.HasPrefix(target, "~") || strings.Contains(target, "$") {
			continue
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(cwd, target)
		}
		resolved = append(resolved, filepath.Clean(target))
	}
	return resolved
}

func withoutAssignments(words []string) []string {
	for len(words) > 0 && isAssignment(words[0]) {
		words = words[1:]
	}
	return words
}

func isAssignment(word string) bool {
	name, _, found := strings.Cut(word, "=")
	return found && name != "" && !strings.ContainsAny(name, "/-.")
}

func toolTargets(tool string, args []string) []string {
	switch tool {
	case "tee":
		return operands(args)
	case "sed":
		return sedTargets(args)
	case "cp", "mv", "install":
		return copyTargets(operands(args), directoryOption(args))
	}
	return nil
}

func operands(args []string) []string {
	var found []string
	for idx := 0; idx < len(args); idx++ {
		switch {
		case args[idx] == "-t":
			idx++
		case strings.HasPrefix(args[idx], "-"):
		default:
			found = append(found, args[idx])
		}
	}
	return found
}

func directoryOption(args []string) string {
	for idx, arg := range args {
		if arg == "-t" && idx+1 < len(args) {
			return args[idx+1]
		}
		if dir, found := strings.CutPrefix(arg, "--target-directory="); found {
			return dir
		}
	}
	return ""
}

func copyTargets(names []string, directory string) []string {
	// A bare destination may name a file or a directory, so both readings are listed.
	if directory != "" {
		return joinBases(directory, names)
	}
	if len(names) < 2 {
		return nil
	}
	dest := names[len(names)-1]
	return append([]string{dest}, joinBases(dest, names[:len(names)-1])...)
}

func joinBases(directory string, names []string) []string {
	joined := make([]string, 0, len(names))
	for _, name := range names {
		joined = append(joined, path.Join(directory, path.Base(name)))
	}
	return joined
}

func sedTargets(args []string) []string {
	inPlace := slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(arg, "-i") || strings.HasPrefix(arg, "--in-place")
	})
	if !inPlace {
		return nil
	}
	var files []string
	scriptGiven := false
	for idx := 0; idx < len(args); idx++ {
		switch arg := args[idx]; {
		case arg == "-e" || arg == "-f":
			scriptGiven = true
			idx++
		case strings.HasPrefix(arg, "-"):
		case !scriptGiven:
			scriptGiven = true
		default:
			files = append(files, arg)
		}
	}
	return files
}
