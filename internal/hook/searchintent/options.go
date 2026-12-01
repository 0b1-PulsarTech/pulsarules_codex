package searchintent

import (
	"slices"
	"strings"
)

func shortValueFlags() string { return "tTgeAfBCmdjDM" }

func longValueFlags() []string {
	return []string{
		"type",
		"type-not",
		"type-add",
		"glob",
		"iglob",
		"regexp",
		"file",
		"max-count",
		"after-context",
		"before-context",
		"context",
		"include",
		"exclude",
		"exclude-dir",
		"max-depth",
		"threads",
		"replace",
		"encoding",
		"sort",
		"sortr",
		"pre",
		"ignore-file",
		"max-filesize",
		"engine",
	}
}

type option struct {
	name  string
	value string
	skip  int
}

func readOption(arg string, next []string) option {
	if long, isLong := strings.CutPrefix(arg, "--"); isLong {
		name, value, attached := strings.Cut(long, "=")
		if !attached && slices.Contains(longValueFlags(), name) && len(next) > 0 {
			return option{name: name, value: next[0], skip: 1}
		}
		return option{name: name, value: value}
	}
	for at, char := range arg[1:] {
		if !strings.ContainsRune(shortValueFlags(), char) {
			continue
		}
		if rest := arg[at+2:]; rest != "" {
			return option{name: string(char), value: rest}
		}
		if len(next) > 0 {
			return option{name: string(char), value: next[0], skip: 1}
		}
	}
	return option{}
}

func parseGrep(args []string) (search, bool) {
	one, afterDash, ok := scanGrep(args)
	one.paths = slices.Concat(one.paths, afterDash)
	return one, ok
}

func parseGitGrep(args []string) (search, bool) {
	one, afterDash, ok := scanGrep(args)
	one.paths = afterDash
	return one, ok
}

func scanGrep(args []string) (one search, afterDash []string, ok bool) {
	fromFlag := false
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		if arg == "--" {
			afterDash = args[idx+1:]
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			one.paths = append(one.paths, arg)
			continue
		}
		opt := readOption(arg, args[idx+1:])
		idx += opt.skip
		switch opt.name {
		case "t", "type":
			one.types = append(one.types, opt.value)
		case "g", "iglob", "glob", "include":
			one.globs = append(one.globs, opt.value)
		case "e", "regexp":
			one.pattern, fromFlag = opt.value, true
		case "f", "file":
			return search{}, nil, false
		}
	}
	if !fromFlag {
		one, afterDash = takePattern(one, afterDash)
	}
	return one, afterDash, true
}

func takePattern(one search, afterDash []string) (search, []string) {
	switch {
	case len(one.paths) > 0:
		one.pattern, one.paths = one.paths[0], one.paths[1:]
	case len(afterDash) > 0:
		one.pattern, afterDash = afterDash[0], afterDash[1:]
	}
	return one, afterDash
}

func parseFind(args []string) search {
	one := search{find: true}
	scanning := true
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		if scanning && !strings.HasPrefix(arg, "-") && arg != "(" && arg != "!" {
			one.paths = append(one.paths, arg)
			continue
		}
		scanning = false
		if slices.Contains([]string{"-name", "-iname", "-path", "-ipath"}, arg) &&
			idx+1 < len(args) {
			one.globs = append(one.globs, args[idx+1])
			idx++
		}
	}
	return one
}
