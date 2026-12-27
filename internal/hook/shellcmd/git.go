package shellcmd

import (
	"path"
	"slices"
	"strings"
)

func GitArgs(words []string) (args []string, isGit bool) {
	if len(words) == 0 || path.Base(words[0]) != "git" {
		return nil, false
	}
	valued := []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"}
	rest := words[1:]
	for idx := 0; idx < len(rest); idx++ {
		switch {
		case slices.Contains(valued, rest[idx]):
			idx++
		case strings.HasPrefix(rest[idx], "-"):
		default:
			return rest[idx:], true
		}
	}
	return nil, true
}
