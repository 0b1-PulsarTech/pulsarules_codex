package unawaited

import (
	"path"
	"strings"
)

type reader func(string) ([]byte, bool)

func (read reader) rooted(importer, target, literal string) bool {
	module := strings.ReplaceAll(literal, ".", "/")
	for _, suffix := range []string{module + ".py", module + "/__init__.py"} {
		prefix, isSuffix := strings.CutSuffix(target, suffix)
		if isSuffix && (prefix == "" || strings.HasSuffix(prefix, "/")) {
			return read.isRoot(path.Clean(prefix), importer)
		}
	}
	return false
}

func (read reader) isRoot(dir, importer string) bool {
	if dir == "." {
		return true
	}
	// A src that is itself a package is imported by name, never searched.
	isSource := path.Base(dir) == "src"
	if isSource && read.has(dir, "__init__.py") {
		return false
	}
	if dir == "src" {
		return true
	}
	if read.has(dir, "pyproject.toml") {
		return strings.HasPrefix(importer, dir+"/")
	}
	project := path.Dir(dir)
	return isSource && read.has(project, "pyproject.toml") &&
		strings.HasPrefix(importer, project+"/")
}

func (read reader) has(dir, name string) bool {
	_, isFound := read(path.Join(dir, name))
	return isFound
}
