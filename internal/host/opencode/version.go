package opencode

import (
	"regexp"
	"strconv"
	"strings"
)

func VersionWarning(output string) string {
	const oldMajor = 1
	found := regexp.MustCompile(`\bv?(\d+)\.\d+\.\d+`).FindStringSubmatch(output)
	if found == nil {
		return ""
	}
	// The pattern holds digits only, so a failure here is a number no release will carry.
	major, err := strconv.Atoi(found[1])
	if err != nil || major != oldMajor {
		return ""
	}
	return "opencode plugin: " + strings.TrimSpace(output) +
		" refuses this plugin, which needs opencode 2.x; no agent hook runs there"
}
