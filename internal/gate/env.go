package gate

import (
	"slices"
	"strings"
)

const goFlagsName = "GOFLAGS"

func JoinGoFlags(base, added string) string {
	extra := strings.Fields(added)
	kept := slices.DeleteFunc(strings.Fields(base), func(flag string) bool {
		return slices.ContainsFunc(extra, func(other string) bool {
			return goFlagName(other) == goFlagName(flag)
		})
	})
	return strings.Join(append(kept, extra...), " ")
}

func mergeEnv(base, over []string) []string {
	if len(over) == 0 {
		return base
	}
	merged := slices.Clone(base)
	for _, pair := range over {
		name, value, _ := strings.Cut(pair, "=")
		at := lastNamed(merged, name)
		if at < 0 {
			merged = append(merged, pair)
			continue
		}
		if name == goFlagsName {
			// Two GOFLAGS would shadow each other, so the flags of both sides are kept.
			_, kept, _ := strings.Cut(merged[at], "=")
			pair = goFlagsName + "=" + JoinGoFlags(kept, value)
		}
		merged[at] = pair
	}
	return merged
}

func lastNamed(pairs []string, name string) int {
	for idx, pair := range slices.Backward(pairs) {
		if held, _, _ := strings.Cut(pair, "="); held == name {
			return idx
		}
	}
	return -1
}

func goFlagName(flag string) string {
	name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
	return name
}
