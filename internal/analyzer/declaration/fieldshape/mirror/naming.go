package mirror

import (
	"slices"
	"strings"
)

func endsWithRole(name string, suffixes []string) bool {
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return name != suffix && strings.HasSuffix(name, suffix)
	})
}

func isStem(first, second string, suffixes []string) bool {
	if isDependencies(first, second) || isDependencies(second, first) {
		return true
	}
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return first+suffix == second || second+suffix == first
	})
}

func isDependencies(name, other string) bool {
	return name == "UseCase" && (other == "Dependencies" || other == "Deps")
}

func (judge Judge) stemOrOneSided(left, right Side) bool {
	return isStem(left.Name, right.Name, judge.cfg.Suffixes) ||
		endsWithRole(left.Name, judge.cfg.Suffixes) != endsWithRole(right.Name, judge.cfg.Suffixes)
}
