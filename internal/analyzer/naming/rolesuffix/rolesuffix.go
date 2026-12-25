package rolesuffix

import (
	"slices"
	"strings"
)

func Default() []string {
	return []string{"Request", "Response", "Query", "Result", "Row", "Item", "Entry"}
}

func Qualifies(name string, suffixes []string) bool {
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return strings.HasSuffix(name, suffix) && len(name) > len(suffix)
	})
}
