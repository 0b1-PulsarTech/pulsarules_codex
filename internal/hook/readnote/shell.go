package readnote

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

type window struct {
	files []string
	start int
	// count is the number of lines asked for; zero reads to the end of the file.
	count int
}

func shellReads(command, cwd string) []Read {
	cmds := shellcmd.Commands(command)
	var reads []Read
	for idx, cmd := range cmds {
		words := unwrap(cmd.Words)
		if len(words) == 0 {
			continue
		}
		if words[0] == "cd" {
			if len(words) == 2 {
				cwd = absolute(cwd, words[1])
			}
			continue
		}
		if reachesContext(cmds, idx) {
			reads = append(reads, readsOf(cmd, words, cwd)...)
		}
	}
	return reads
}

func unwrap(words []string) []string {
	if len(words) == 0 || !strings.HasPrefix(words[0], "(") {
		return words
	}
	out := slices.Clone(words)
	out[0] = strings.TrimLeft(out[0], "(")
	if out[0] == "" {
		out = out[1:]
	}
	if last := len(out) - 1; last >= 0 {
		out[last] = strings.TrimRight(out[last], ")")
		if out[last] == "" {
			out = out[:last]
		}
	}
	return out
}

func reachesContext(cmds []shellcmd.Command, idx int) bool {
	for _, redirect := range cmds[idx].Redirects {
		if redirect.Writes() {
			return false
		}
	}
	if idx+1 >= len(cmds) || !cmds[idx+1].Piped {
		return true
	}
	return passesThrough(cmds[idx+1]) && reachesContext(cmds, idx+1)
}

func passesThrough(cmd shellcmd.Command) bool {
	words := unwrap(cmd.Words)
	if len(words) == 0 {
		return false
	}
	switch path.Base(words[0]) {
	case "tee":
		return true
	case "cat":
		return len(operands(words[1:])) == 0
	default:
		return false
	}
}

func readsOf(cmd shellcmd.Command, words []string, cwd string) []Read {
	win, ok := windowOf(path.Base(words[0]), words[1:])
	if !ok {
		return nil
	}
	if len(win.files) == 0 {
		win.files = stdinFiles(cmd)
	}
	return filesRead(win.files, cwd, win.start, win.count)
}

func windowOf(name string, args []string) (window, bool) {
	switch name {
	case "cat":
		return window{files: operands(args), start: 1}, true
	case "head":
		return headWindow(args)
	case "tail":
		return tailWindow(args)
	case "sed":
		return sedWindow(args)
	case "nl":
		return window{files: nlOperands(args), start: 1}, true
	case "awk":
		return awkWindow(args)
	default:
		return window{}, false
	}
}

func stdinFiles(cmd shellcmd.Command) []string {
	var files []string
	for _, redirect := range cmd.Redirects {
		if redirect.Op == "<" || redirect.Op == "0<" {
			files = append(files, redirect.Target)
		}
	}
	return files
}

func operands(args []string) []string {
	var files []string
	for _, arg := range args {
		if arg != "-" && !strings.HasPrefix(arg, "-") {
			files = append(files, arg)
		}
	}
	return files
}

func filesRead(files []string, cwd string, start, count int) []Read {
	reads := make([]Read, 0, len(files))
	for _, file := range files {
		if strings.ContainsAny(file, "$`") {
			continue
		}
		reads = append(reads, Read{Path: absolute(cwd, file), Start: start, Count: count})
	}
	return reads
}
