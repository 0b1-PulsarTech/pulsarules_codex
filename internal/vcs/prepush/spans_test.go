package prepush

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestSpans(t *testing.T) {
	t.Parallel()

	repo := newFixture(t)
	root := repo.repo.Root()
	vcstest.Git(t, root, "tag", "-a", "-m", "release", "v1", repo.tip)
	annotated := vcstest.Git(t, root, "rev-parse", "v1")
	line := func(local, remoteRef, remote string) string {
		return "refs/heads/feat/acme " + local + " " + remoteRef + " " + remote + "\n"
	}
	newBranch := line(repo.tip, "refs/heads/feat/acme", repo.zero)
	span := func(tip, branch string, commits int) Span {
		return Span{Tip: tip, Branch: branch, Commits: commits, RemoteRefs: "--remotes=origin"}
	}
	whole := span(repo.tip, "feat/acme", 2)
	published := whole
	published.Commits, published.RemoteTip = 1, repo.middle
	mirrored := whole
	mirrored.Commits, mirrored.RemoteRefs = 3, "--remotes"
	vcstest.Git(t, root, "remote", "add", "origin", "/srv/acme.git")
	vcstest.Git(t, root, "remote", "add", "mirror", "/srv/mirror.git")

	testCases := []struct {
		name    string
		remote  string
		refs    string
		want    []Span
		wantErr error
	}{
		{name: "nothing to push"},
		{name: "a new branch sends what the remote lacks", refs: newBranch, want: []Span{whole}},
		{
			name: "a published branch also excludes the remote commit",
			refs: line(repo.tip, "refs/heads/feat/acme", repo.middle),
			want: []Span{published},
		},
		{
			name: "a remote commit this clone lacks leaves the refs to exclude",
			refs: line(repo.tip, "refs/heads/feat/acme", repo.gone),
			want: []Span{whole},
		},
		{
			name:   "a remote with no ref gets everything",
			remote: "mirror",
			refs:   newBranch,
			want: []Span{{
				Tip: repo.tip, Branch: "feat/acme", Commits: 3, RemoteRefs: "--remotes=mirror",
			}},
		},
		{
			name:   "an unknown url excludes what any remote holds",
			remote: "/srv/other.git",
			refs:   newBranch,
			want: []Span{
				{Tip: repo.tip, Branch: "feat/acme", Commits: 2, RemoteRefs: "--remotes"},
			},
		},
		{name: "a delete", refs: line(repo.zero, "refs/heads/feat/acme", repo.tip)},
		{
			name: "an annotated tag is read as its commit",
			refs: line(annotated, "refs/tags/v1", repo.zero),
			want: []Span{span(repo.tip, "", 2)},
		},
		{name: "a tag of a blob", refs: line(repo.blob, "refs/tags/blob", repo.zero)},
		{
			name: "a tag on a published commit",
			refs: line(repo.published, "refs/tags/v0", repo.zero),
		},
		{
			name: "a new branch with no commit of its own keeps its name",
			refs: line(repo.published, "refs/heads/feat/empty", repo.zero),
			want: []Span{span(repo.published, "feat/empty", 0)},
		},
		{
			name: "a tag beside its branch is judged once",
			refs: line(annotated, "refs/tags/v1", repo.zero) + newBranch + newBranch,
			want: []Span{whole},
		},
		{
			name: "a local revision typed with spaces",
			refs: "feat/acme@{2 days ago} " + repo.tip + " refs/heads/feat/acme " + repo.zero,
			want: []Span{whole},
		},
		{name: "a short line", refs: "refs/heads/x " + repo.tip + "\n", wantErr: ErrMalformedRef},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			remote := cmp.Or(testCase.remote, "origin")
			got, err := Spans(repo.repo, remote, strings.NewReader(testCase.refs))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Spans() err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Spans() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
