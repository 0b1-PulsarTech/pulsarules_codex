package readnote

import (
	"strconv"
	"strings"
)

type sedArgs struct {
	quiet   bool
	scripts []string
	files   []string
}

func sedWindow(args []string) (window, bool) {
	parsed, ok := parseSed(args)
	if !ok {
		return window{}, false
	}
	if len(parsed.scripts) == 0 && len(parsed.files) > 0 {
		parsed.scripts, parsed.files = parsed.files[:1], parsed.files[1:]
	}
	return sedScripts(parsed)
}

func parseSed(args []string) (parsed sedArgs, ok bool) {
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		if script, skip, isScript := expression(args, idx); isScript {
			parsed.scripts = append(parsed.scripts, script)
			idx += skip
			continue
		}
		switch {
		case arg == "-n" || arg == "--quiet" || arg == "--silent":
			parsed.quiet = true
		case isHarmlessSedFlag(arg):
		case strings.HasPrefix(arg, "-"):
			return sedArgs{}, false
		default:
			parsed.files = append(parsed.files, arg)
		}
	}
	return parsed, true
}

func expression(args []string, idx int) (script string, skip int, ok bool) {
	arg := args[idx]
	if value, found := strings.CutPrefix(arg, "--expression="); found {
		return value, 0, true
	}
	if (arg == "-e" || arg == "--expression") && idx+1 < len(args) {
		return args[idx+1], 1, true
	}
	return "", 0, false
}

func isHarmlessSedFlag(arg string) bool {
	return arg == "-E" || arg == "-r" || arg == "-s" || arg == "--regexp-extended"
}

func sedScripts(parsed sedArgs) (window, bool) {
	if parsed.quiet {
		if len(parsed.scripts) != 1 {
			return window{}, false
		}
		start, count, ok := printRange(parsed.scripts[0])
		return window{files: parsed.files, start: start, count: count}, ok
	}
	for _, script := range parsed.scripts {
		if script != "" && script != "p" && !isSubstitution(script) {
			return window{}, false
		}
	}
	return window{files: parsed.files, start: 1}, len(parsed.scripts) > 0
}

func isSubstitution(script string) bool {
	const shortest, delimiters = 4, 3
	if len(script) < shortest || script[0] != 's' {
		return false
	}
	delimiter := script[1]
	isWord := delimiter == '_' || delimiter >= '0' && delimiter <= '9' ||
		delimiter >= 'a' && delimiter <= 'z' || delimiter >= 'A' && delimiter <= 'Z'
	return !isWord && delimiter != ' ' && delimiter != '\\' &&
		strings.Count(script, string(delimiter)) >= delimiters
}

func printRange(script string) (first, count int, ok bool) {
	body, found := strings.CutSuffix(script, "p")
	if !found {
		return 0, 0, false
	}
	if body == "" {
		return 1, 0, true
	}
	head, last, ranged := strings.Cut(body, ",")
	start, err := strconv.Atoi(head)
	if err != nil || start < 1 {
		return 0, 0, false
	}
	switch {
	case !ranged:
		return start, 1, true
	case last == "$":
		return start, 0, true
	}
	end, err := strconv.Atoi(last)
	if err != nil || end < start {
		return 0, 0, false
	}
	return start, end - start + 1, true
}
