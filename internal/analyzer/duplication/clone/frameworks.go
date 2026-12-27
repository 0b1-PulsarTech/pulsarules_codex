package clone

import (
	"path"
	"slices"
	"strings"
)

func isFrameworkName(file, name string) bool {
	base := path.Base(file)
	ext := path.Ext(base)
	if ext == ".svelte" {
		return false
	}
	if strings.Contains("/"+file, "/src/params/") {
		return name == "match"
	}
	return slices.Contains(dictatedNames(strings.TrimSuffix(base, ext)), name)
}

func dictatedNames(stem string) []string {
	switch stem {
	case "+page":
		return []string{"load", "entries"}
	case "+page.server":
		return []string{"load", "actions", "entries"}
	case "+layout", "+layout.server":
		return []string{"load"}
	case "+server":
		return []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "QUERY",
			"fallback", "entries",
		}
	case "hooks.server":
		return []string{
			"handle", "handleFetch", "handleError", "handleValidationError", "init",
		}
	case "hooks.client":
		return []string{"handleError", "init"}
	case "hooks":
		return []string{"reroute", "transport"}
	}
	return nil
}
