package shapes

import (
	"path"
	"slices"
	"strings"
)

const initModule = "__init__"

func PackagePath(file string) string {
	parts := strings.Split(strings.TrimSuffix(file, path.Ext(file)), "/")
	if cut := slices.Index(parts, "src"); cut >= 0 && cut < len(parts)-1 {
		parts = parts[cut+1:]
	}
	if len(parts) > 1 && parts[len(parts)-1] == initModule {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, ".")
}

func packageDir(file string) string {
	module := PackagePath(file)
	if path.Base(strings.TrimSuffix(file, path.Ext(file))) == initModule {
		return module
	}
	dir, _, _ := strings.CutLast(module, ".")
	if dir == module {
		return ""
	}
	return dir
}

func relativeBase(dir string, dots int) string {
	parts := strings.Split(dir, ".")
	keep := len(parts) - (dots - 1)
	if dir == "" || keep <= 0 {
		return ""
	}
	return strings.Join(parts[:keep], ".")
}
