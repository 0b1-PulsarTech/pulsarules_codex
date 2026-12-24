package gate

import (
	"slices"
	"strings"
)

func JoinGoFlags(base, added string) string {
	extra := strings.Fields(added)
	kept := slices.DeleteFunc(strings.Fields(base), func(flag string) bool {
		return slices.ContainsFunc(extra, func(other string) bool {
			return goFlagName(other) == goFlagName(flag)
		})
	})
	return strings.Join(append(kept, extra...), " ")
}

func goFlagName(flag string) string {
	name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
	return name
}
