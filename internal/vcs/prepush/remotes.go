package prepush

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func remoteRefs(root, remote string) (string, error) {
	names, err := vcs.RunGit(context.Background(), gitTimeout, root, "remote")
	if err != nil {
		return "", fmt.Errorf("list remotes: %w", err)
	}
	known := strings.Fields(names)
	if slices.Contains(known, remote) {
		return "--remotes=" + remote, nil
	}
	var matched []string
	for _, name := range known {
		urls, urlErr := remoteURLs(root, name)
		if urlErr != nil {
			return "", urlErr
		}
		if slices.Contains(urls, remote) {
			matched = append(matched, "--remotes="+name)
		}
	}
	// A URL no remote carries says nothing of its refs, so what any remote holds counts as sent.
	return cmp.Or(strings.Join(matched, " "), "--remotes"), nil
}

func remoteURLs(root, name string) ([]string, error) {
	var urls []string
	for _, args := range [][]string{
		{"remote", "get-url", "--all", name},
		{"remote", "get-url", "--push", "--all", name},
	} {
		out, err := vcs.RunGit(context.Background(), gitTimeout, root, args...)
		if err != nil {
			return nil, fmt.Errorf("read the url of a remote: %w", err)
		}
		urls = append(urls, strings.Split(out, "\n")...)
	}
	return urls, nil
}
