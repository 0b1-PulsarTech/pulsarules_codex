package readnote

import (
	"strconv"
	"strings"
)

func lineCount(args []string) (value string, rest []string, ok bool) {
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		switch {
		case (arg == "-n" || arg == "--lines") && idx+1 < len(args):
			idx++
			value = args[idx]
		case strings.HasPrefix(arg, "--lines="):
			value = strings.TrimPrefix(arg, "--lines=")
		case strings.HasPrefix(arg, "-n"):
			value = arg[2:]
		case len(arg) > 1 && arg[0] == '-' && arg[1] >= '0' && arg[1] <= '9':
			value = arg[1:]
		case strings.HasPrefix(arg, "-") && arg != "-":
			return "", nil, false
		default:
			rest = append(rest, arg)
		}
	}
	return value, rest, true
}

func headWindow(args []string) (window, bool) {
	const standard = 10
	value, files, ok := lineCount(args)
	return window{files: files, start: 1, count: atoi(value, standard)}, ok
}

func tailWindow(args []string) (window, bool) {
	const standard = 10
	value, files, ok := lineCount(args)
	if from, isFrom := strings.CutPrefix(value, "+"); isFrom {
		return window{files: files, start: atoi(from, 1)}, ok
	}
	return window{files: files, start: 1, count: atoi(value, standard)}, ok
}

func atoi(text string, fallback int) int {
	value, err := strconv.Atoi(text)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func nlOperands(args []string) []string {
	const valued = "bdfhilnsvw"
	var files []string
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		switch {
		case len(arg) == 2 && arg[0] == '-' && strings.Contains(valued, arg[1:]):
			idx++
		case strings.HasPrefix(arg, "-"):
		default:
			files = append(files, arg)
		}
	}
	return files
}

func awkWindow(args []string) (window, bool) {
	var rest []string
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		switch {
		case arg == "-F" || arg == "-v":
			idx++
		case strings.HasPrefix(arg, "-") && arg != "-":
		default:
			rest = append(rest, arg)
		}
	}
	if len(rest) == 0 {
		return window{}, false
	}
	program := strings.Join(strings.Fields(rest[0]), "")
	isPrintAll := program == "1" || program == "{print}" || program == "{print$0}"
	return window{files: rest[1:], start: 1}, isPrintAll
}
