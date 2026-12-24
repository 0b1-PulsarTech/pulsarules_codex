package prepush

import (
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
	whole := Span{Base: repo.published, Tip: repo.tip, Branch: "feat/acme"}

	testCases := []struct {
		name    string
		remote  string
		refs    string
		want    []Span
		wantErr error
	}{
		{name: "nothing to push"},
		{name: "a new branch starts at the remote trunk", refs: newBranch, want: []Span{whole}},
		{
			name: "a published branch starts at the remote commit",
			refs: line(repo.tip, "refs/heads/feat/acme", repo.middle),
			want: []Span{{Base: repo.middle, Tip: repo.tip, Branch: "feat/acme"}},
		},
		{
			name: "a remote commit this clone lacks falls back to the trunk",
			refs: line(repo.tip, "refs/heads/feat/acme", repo.gone),
			want: []Span{whole},
		},
		{
			name:   "a remote with no trunk gets everything",
			remote: "mirror",
			refs:   newBranch,
			want:   []Span{{Base: repo.emptyTree, Tip: repo.tip, Branch: "feat/acme"}},
		},
		{name: "a delete", refs: line(repo.zero, "refs/heads/feat/acme", repo.tip)},
		{
			name: "an annotated tag is read as its commit",
			refs: line(annotated, "refs/tags/v1", repo.zero),
			want: []Span{{Base: repo.published, Tip: repo.tip}},
		},
		{name: "a tag of a blob", refs: line(repo.blob, "refs/tags/blob", repo.zero)},
		{
			name: "a tag on a published commit",
			refs: line(repo.published, "refs/tags/v0", repo.zero),
		},
		{
			name: "a new branch with no commit of its own keeps its name",
			refs: line(repo.published, "refs/heads/feat/empty", repo.zero),
			want: []Span{{Base: repo.published, Tip: repo.published, Branch: "feat/empty"}},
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

			remote := testCase.remote
			if remote == "" {
				remote = "origin"
			}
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
