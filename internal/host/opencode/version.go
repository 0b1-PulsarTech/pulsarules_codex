package opencode

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func VersionWarning(output string) string {
	const oldestMajor = 2
	found := regexp.MustCompile(`\bv?(\d+)\.\d+\.\d+`).FindStringSubmatch(output)
	if found == nil {
		return ""
	}
	// The pattern holds digits only, so a failure here is a number no release will carry.
	major, err := strconv.Atoi(found[1])
	if err != nil || major >= oldestMajor {
		return ""
	}
	return "opencode plugin: " + strings.TrimSpace(output) +
		" refuses this plugin, which needs opencode 2.x; no agent hook runs there"
}

func InstalledVersion(ctx context.Context) string {
	const versionTimeout = 5 * time.Second
	bounded, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	out, err := exec.CommandContext(bounded, "opencode", "--version").Output()
	if err != nil {
		return ""
	}
	return string(out)
}
