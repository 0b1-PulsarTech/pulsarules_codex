package version

import (
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"strings"
)

const fallbackVersion = "0.7.1"

func Names() []string {
	return []string{"version", "-v", "--version"}
}

func IsVersion(command string) bool {
	return slices.Contains(Names(), command)
}

func PrintVersion() {
	_, _ = fmt.Fprintf(os.Stdout, "pulsarules_cli %s\n", Current())
}

func Current() string {
	build, _ := debug.ReadBuildInfo()
	return formatVersion(build)
}

func formatVersion(build *debug.BuildInfo) string {
	// simplification: vcs.revision is trusted as-is; a worktree nested in its
	// own main checkout carries the main checkout's revision. Upgrade path:
	// hash embedded knowledge instead of reading the stamp.
	if build == nil {
		return fallbackVersion
	}
	revision := buildRevision(build)
	release := build.Main.Version
	if release == "" || release == "(devel)" {
		// Without a vcs stamp (go run) the version is fallbackVersion, the last tagged release.
		if revision == "" {
			return fallbackVersion
		}
		return "devel+" + revision
	}
	// A pseudo-version already ends in the revision it was derived from.
	if revision == "" || strings.Contains(release, revision) {
		return release
	}
	return release + "+" + revision
}

func buildRevision(build *debug.BuildInfo) string {
	const shortRevisionLen = 12
	for _, setting := range build.Settings {
		if setting.Key != "vcs.revision" {
			continue
		}
		if len(setting.Value) > shortRevisionLen {
			return setting.Value[:shortRevisionLen]
		}
		return setting.Value
	}
	return ""
}
