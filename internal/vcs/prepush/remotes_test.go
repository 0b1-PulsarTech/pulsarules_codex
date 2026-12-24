package prepush

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRemoteRefs(t *testing.T) {
	t.Parallel()

	const (
		fetchURL = "https://example.test/acme.git"
		pushURL  = "ssh://example.test/acme.git"
	)
	root := newFixture(t).repo.Root()
	vcstest.Git(t, root, "remote", "add", "origin", fetchURL)
	vcstest.Git(t, root, "remote", "set-url", "--push", "origin", pushURL)
	vcstest.Git(t, root, "remote", "add", "copy", fetchURL)

	testCases := []struct {
		name   string
		remote string
		want   string
	}{
		{name: "a remote by name reads its own refs", remote: "origin", want: "--remotes=origin"},
		{
			name:   "a push url reads the refs of its remote",
			remote: pushURL,
			want:   "--remotes=origin",
		},
		{
			name:   "a url two remotes share reads both",
			remote: fetchURL, want: "--remotes=copy --remotes=origin",
		},
		{name: "an unknown url reads every remote", remote: "/srv/other.git", want: "--remotes"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := remoteRefs(root, testCase.remote)
			if err != nil {
				t.Fatalf("remoteRefs: %v", err)
			}
			if got != testCase.want {
				t.Fatalf("remoteRefs(%s) = %q, want %q", testCase.remote, got, testCase.want)
			}
		})
	}
}
