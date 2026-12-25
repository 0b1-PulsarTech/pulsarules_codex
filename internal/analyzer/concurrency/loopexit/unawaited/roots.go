package unawaited

import (
	"path"
	"strings"
)

type reader func(string) ([]byte, bool)

func (read reader) rooted(target, literal string) bool {
	module := strings.ReplaceAll(literal, ".", "/")
	for _, suffix := range []string{module + ".py", module + "/__init__.py"} {
		prefix, isSuffix := strings.CutSuffix(target, suffix)
		if isSuffix && (prefix == "" || strings.HasSuffix(prefix, "/")) {
			return read.isRoot(path.Clean(prefix))
		}
	}
	return false
}

func (read reader) isRoot(dir string) bool {
	if dir == "." || dir == "src" || read.hasProject(dir) {
		return true
	}
	return path.Base(dir) == "src" && read.hasProject(path.Dir(dir))
}

func (read reader) hasProject(dir string) bool {
	_, isFound := read(path.Join(dir, "pyproject.toml"))
	return isFound
}
