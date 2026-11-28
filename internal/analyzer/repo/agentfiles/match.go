package agentfiles

import (
	"path"
	"slices"
	"strings"
)

func isAgentPath(file string) bool {
	dirs := agentDirs()
	file = strings.ToLower(file)
	dir, base := path.Split(file)
	if isAgentName(base) {
		return true
	}
	for segment := range strings.SplitSeq(strings.TrimSuffix(dir, "/"), "/") {
		if slices.Contains(dirs, segment) {
			return true
		}
	}
	return false
}
