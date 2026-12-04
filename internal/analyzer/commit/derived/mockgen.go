package derived

import (
	"path"
	"slices"
	"strings"
)

func Mockgen(file string, head []byte) []Link {
	var links []Link
	dir := path.Dir(file)
	for line := range strings.Lines(string(head)) {
		args, found := mockgenArgs(line)
		if !found {
			continue
		}
		destination := flagValue(args, "destination")
		if destination == "" {
			continue
		}
		sources := []string{file}
		if source := path.Join(dir, flagValue(args, "source")); source != file && source != dir {
			sources = append(sources, source)
		}
		output := path.Join(dir, destination)
		if slices.Contains(sources, output) {
			continue
		}
		links = append(links, Link{Sources: sources, Outputs: []string{output}})
	}
	return links
}

func mockgenArgs(line string) ([]string, bool) {
	rest, isDirective := strings.CutPrefix(strings.TrimSpace(line), "//go:generate ")
	if !isDirective {
		return nil, false
	}
	fields := strings.Fields(rest)
	for idx, field := range fields {
		name, _, _ := strings.Cut(field, "@")
		if path.Base(name) == "mockgen" {
			return fields[idx+1:], true
		}
	}
	return nil, false
}

func flagValue(args []string, name string) string {
	for idx, arg := range args {
		flag, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if flag != name || !strings.HasPrefix(arg, "-") {
			continue
		}
		if !hasValue && idx+1 < len(args) {
			value = args[idx+1]
		}
		return strings.Trim(value, `"'`)
	}
	return ""
}
