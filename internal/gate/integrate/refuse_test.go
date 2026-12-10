package integrate

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRunRefusals(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		setup func(testing.TB, fixture, *Request)
		want  error
	}{
		{"dirty branch tree", func(tb testing.TB, fix fixture, _ *Request) {
			tb.Helper()
			writeFile(tb, fix.featDir, "feat.txt", "changed\n")
		}, ErrDirty},
		{"dirty target tree", func(tb testing.TB, fix fixture, _ *Request) {
			tb.Helper()
			writeFile(tb, fix.mainDir, "stray.txt", "x\n")
		}, ErrDirty},
		{"wrong branch", func(tb testing.TB, fix fixture, _ *Request) {
			tb.Helper()
			vcstest.Git(tb, fix.featDir, "switch", "-q", "-c", "other")
		}, ErrWrongBranch},
		{"detached head", func(tb testing.TB, fix fixture, _ *Request) {
			tb.Helper()
			vcstest.Git(tb, fix.featDir, "switch", "-q", "--detach")
		}, ErrDetached},
		{"target not checked out", func(_ testing.TB, _ fixture, req *Request) {
			req.Target = "missing"
		}, ErrNotCheckedOut},
		{"nothing to merge", func(tb testing.TB, fix fixture, _ *Request) {
			tb.Helper()
			vcstest.Git(tb, fix.featDir, "reset", "-q", "--hard", "main")
		}, ErrNoCommits},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			req := fix.request()
			testCase.setup(t, fix, &req)
			mainTip := head(t, fix.mainDir)

			_, err := Run(t.Context(), req)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("err = %v, want %v", err, testCase.want)
			}
			if head(t, fix.mainDir) != mainTip {
				t.Fatalf("target moved on a refusal")
			}
			refs := vcstest.Git(t, fix.mainDir, "for-each-ref", "refs/pulsarules")
			if refs != "" {
				t.Fatalf("refusal wrote refs: %s", refs)
			}
		})
	}
}
