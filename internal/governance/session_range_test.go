package governance

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func rangeFixture(t *testing.T) *Session {
	t.Helper()
	dir := t.TempDir()
	vcstest.Init(t, dir)
	body := "package demo\n\n// bad note \xe2\x80\x94 trips typographic-markers\n"
	for _, name := range []string{"outside.go", "inside.go", "renamed_from.go", "gone.go"} {
		writeFileAtDir(t, dir, name, body)
	}
	vcstest.Git(t, dir, "add", "-A")
	vcstest.Git(t, dir, "commit", "-q", "-m", ":ghost: Initial Commit")
	vcstest.Git(t, dir, "tag", "base")
	writeFileAtDir(t, dir, "inside.go", body+"\nvar edited = 1\n")
	vcstest.Git(t, dir, "mv", "renamed_from.go", "renamed_to.go")
	vcstest.Git(t, dir, "rm", "-q", "gone.go")
	vcstest.Git(t, dir, "add", "-A")
	vcstest.Git(t, dir, "commit", "-q", "-m", ":bug: fix(demo): Touch some files")

	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	cfg := config.Defaults()
	cfg.ApplyPreset()
	return NewSession(repo, idx, testCatalog(t), cfg)
}

func TestSession_Analyze_RangeNarrowsPerFileFindings(t *testing.T) {
	t.Parallel()

	sess := rangeFixture(t)
	testCases := []struct {
		name string
		req  Request
		want []string
	}{
		{
			name: "no range, all files: every file reports",
			req:  Request{Scope: ScopeHistory, Files: FileSetAll},
			want: []string{"inside.go", "outside.go", "renamed_to.go"},
		},
		{
			name: "range keeps edits and renames, drops deletions and untouched files",
			req:  Request{Scope: ScopeHistory, Range: "base..HEAD"},
			want: []string{"inside.go", "renamed_to.go"},
		},
		{
			name: "range beats all-files for the file set",
			req:  Request{Scope: ScopeHistory, Files: FileSetAll, Range: "base..HEAD"},
			want: []string{"inside.go", "renamed_to.go"},
		},
		{
			name: "range outside history scope leaves the file set alone",
			req:  Request{Scope: ScopeChanged, Files: FileSetAll, Range: "base..HEAD"},
			want: []string{"inside.go", "outside.go", "renamed_to.go"},
		},
		{
			name: "a lone revision is no span, so the file set is left alone",
			req:  Request{Scope: ScopeHistory, Files: FileSetAll, Range: "HEAD"},
			want: []string{"inside.go", "outside.go", "renamed_to.go"},
		},
	}
	for _, testCase := range testCases {
		var got []string
		for _, hit := range sess.Analyze(testCase.req).Findings {
			if hit.AnalyzerID == "typographic-markers" && !slices.Contains(got, hit.File) {
				got = append(got, hit.File)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, testCase.want) {
			t.Errorf("%s: files = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

func TestSession_Analyze_RangeJudgesMessages(t *testing.T) {
	t.Parallel()

	sess := rangeFixture(t)
	vcstest.Git(t, sess.repo.Root(), "commit", "-q", "--allow-empty", "-m", ":memo: docs: bad")
	testCases := []struct {
		name string
		req  Request
		want []string
	}{
		{
			"history range",
			Request{Scope: ScopeHistory, Range: "base..HEAD"},
			[]string{"commit-desc-capitalize"},
		},
		{"history without a range", Request{Scope: ScopeHistory}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range sess.Analyze(testCase.req).Findings {
				if hit.RuleID == "commits" {
					got = append(got, hit.AnalyzerID)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("commit findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
