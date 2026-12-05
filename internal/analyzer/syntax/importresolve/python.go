package importresolve

import (
	"path"
	"strings"
)

func PythonRelative(importer, module string) (stem string, isRelative bool) {
	rest := strings.TrimLeft(module, ".")
	level := len(module) - len(rest)
	if level == 0 {
		return "", false
	}
	base := path.Dir(importer)
	for range level - 1 {
		base = path.Dir(base)
	}
	return path.Join(base, strings.ReplaceAll(rest, ".", "/")), true
}

func pythonCandidates(base string) []string {
	return []string{base + ".py", base + "/__init__.py"}
}

func (index Index) resolvePython(importer, module string) (string, bool) {
	stem, isRelative := PythonRelative(importer, module)
	if !isRelative {
		return index.resolveSuffix(strings.ReplaceAll(module, ".", "/"), pythonCandidates)
	}
	for _, candidate := range pythonCandidates(stem) {
		if index.known[candidate] {
			return candidate, true
		}
	}
	return "", false
}
