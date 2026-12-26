package kitlayout

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func IsRouteModule(file string) bool {
	return strings.HasPrefix(path.Base(filepath.ToSlash(file)), "+")
}

func IsHooksModule(file string) bool {
	hooks := []string{
		"hooks.ts", "hooks.js", "hooks.client.ts", "hooks.client.js",
		"hooks.server.ts", "hooks.server.js",
	}
	slashed := filepath.ToSlash(file)
	return path.Base(path.Dir(slashed)) == "src" && slices.Contains(hooks, path.Base(slashed))
}

func IsParamMatcher(file string) bool {
	dir := path.Dir(filepath.ToSlash(file))
	isScript := path.Ext(file) == ".ts" || path.Ext(file) == ".js"
	return isScript && path.Base(dir) == "params" && path.Base(path.Dir(dir)) == "src"
}
