package claude

import (
	"regexp"
	"slices"
	"strconv"
)

func VersionWarning(output string) string {
	found := regexp.MustCompile(`^\s*((\d+)\.(\d+)\.(\d+))`).FindStringSubmatch(output)
	if found == nil {
		return ""
	}
	var release []int
	for _, part := range found[2:] {
		// The pattern holds digits only, so a failure here is a number no release will carry.
		number, err := strconv.Atoi(part)
		if err != nil {
			return ""
		}
		release = append(release, number)
	}
	// 2.1.277 is the first release that reads AGENTS.md by itself.
	const firstPatch = 277
	if slices.Compare(release, []int{2, 1, firstPatch}) >= 0 {
		return ""
	}
	return "Claude Code " + found[1] + " does not read AGENTS.md; update to 2.1.277 or later"
}
