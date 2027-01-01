package mergebase

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type tree map[string]string

func write(t *testing.T, dir string, files tree) {
	t.Helper()
	for name, body := range files {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func openWith(t *testing.T, before, after tree, remove ...string) (*vcs.Repository, string) {
	t.Helper()
	dir := t.TempDir()
	vcstest.Git(t, dir, "init", "-q", "-b", "main")
	write(t, dir, before)
	vcstest.Git(t, dir, "add", "-A")
	vcstest.Git(
		t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.test",
		"commit", "-q", "-m", "base",
	)
	write(t, dir, after)
	for _, name := range remove {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	vcstest.Git(t, dir, "add", "-A")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return repo, strings.TrimSpace(vcstest.Git(t, dir, "rev-parse", "HEAD"))
}

func badLines(t *testing.T) func(governance.Repository, governance.Request) findings.Report {
	t.Helper()
	return func(repo governance.Repository, req governance.Request) findings.Report {
		var report findings.Report
		for _, change := range req.Status.Changes {
			body, err := os.ReadFile(filepath.Join(repo.Root(), change.Path))
			if err != nil {
				continue
			}
			for idx, line := range strings.Split(string(body), "\n") {
				if strings.HasPrefix(line, "bad") {
					report.Findings = append(report.Findings, finding.Finding{
						AnalyzerID: "demo", File: change.Path, Line: idx + 1, Message: "bad line",
					})
				}
			}
		}
		return report
	}
}

func TestComparison_New(t *testing.T) {
	t.Parallel()

	const long = "one\ntwo\nthree\nfour\nfive\nsix\nbad old\n"
	testCases := []struct {
		name       string
		before     tree
		after      tree
		remove     []string
		want       []string
		wantHidden int
	}{
		{
			name:       "the old finding is hidden and the added one stays",
			before:     tree{"a.go": "bad old\n"},
			after:      tree{"a.go": "ok\nbad old\nbad new\n"},
			want:       []string{"a.go:3"},
			wantHidden: 1,
		},
		{
			name: "a renamed file is compared with its old name", before: tree{"a.go": long},
			after: tree{"b.go": long + "bad new\n"}, remove: []string{"a.go"},
			want: []string{"b.go:8"}, wantHidden: 1,
		},
		{
			name: "a new file is new", before: tree{"a.go": "ok\n"},
			after: tree{"b.go": "bad new\n"}, want: []string{"b.go:1"},
		},
		{
			name:   "nothing found skips the base",
			before: tree{"a.go": "bad\n"},
			after:  tree{"a.go": "ok\n"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo, commit := openWith(t, testCase.before, testCase.after, testCase.remove...)
			status, err := repo.StatusSince(commit)
			if err != nil {
				t.Fatal(err)
			}
			req := governance.Request{Scope: governance.ScopeChanged, Status: &status}
			analyze := badLines(t)
			result, err := Comparison{Home: repo, Commit: commit, Analyze: analyze}.New(
				req, analyze(repo, req),
			)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, hit := range result.Report.Findings {
				got = append(got, hit.File+":"+string(rune('0'+hit.Line)))
			}
			if !slices.Equal(got, testCase.want) || result.Hidden != testCase.wantHidden {
				t.Errorf("New() = %q with %d hidden, want %q with %d",
					got, result.Hidden, testCase.want, testCase.wantHidden)
			}
			if left := vcstest.Git(
				t,
				repo.Root(),
				"worktree",
				"list",
			); strings.Count(
				left,
				"\n",
			) > 1 {
				t.Errorf("worktrees left behind: %s", left)
			}
		})
	}
}

func TestComparison_New_UnknownCommit(t *testing.T) {
	t.Parallel()

	repo, _ := openWith(t, tree{"a.go": "bad\n"}, tree{"a.go": "bad\nbad\n"})
	req := governance.Request{Scope: governance.ScopeChanged, Status: &vcs.Status{}}
	head := findings.Report{Findings: []finding.Finding{{File: "a.go"}}}
	_, err := Comparison{Home: repo, Commit: "nope", Analyze: badLines(t)}.New(req, head)
	if err == nil {
		t.Fatal("New() err = nil, want the unknown commit")
	}
}

func TestFilesThen_NewFileBringsASibling(t *testing.T) {
	t.Parallel()

	repo, _ := openWith(t, tree{"pkg/old.go": "ok\n", "pkg/note.md": "ok\n"}, nil)
	changes := []vcs.Change{{Path: "pkg/new.go"}, {Path: "other/new.go"}, {Path: "pkg/old.go"}}
	got := filesThen(os.DirFS(repo.Root()), changes, nil)
	want := []vcs.Change{{Path: "pkg/old.go", Extension: ".go"}}
	if !slices.Equal(got, want) {
		t.Errorf("filesThen() = %+v, want %+v", got, want)
	}
}

func TestComparison_New_KeepsTheGaps(t *testing.T) {
	t.Parallel()

	repo, _ := openWith(t, tree{"a.go": "bad\n"}, tree{"a.go": "bad\nbad\n"})
	gaps := []string{"1 go files could not be read: boom"}
	analyze := func(repo governance.Repository, req governance.Request) findings.Report {
		report := badLines(t)(repo, req)
		report.Gaps = gaps
		return report
	}
	status, err := repo.WorktreeStatus()
	if err != nil {
		t.Fatalf("WorktreeStatus: %v", err)
	}
	req := governance.Request{Scope: governance.ScopeChanged, Status: &status}
	result, err := Comparison{Home: repo, Commit: "HEAD", Analyze: analyze}.New(
		req, analyze(repo, req),
	)
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if !slices.Equal(result.Report.Gaps, gaps) {
		t.Errorf("Gaps = %q, want %q", result.Report.Gaps, gaps)
	}
}

func TestComparison_New_SaysTheBaseWasNotRead(t *testing.T) {
	t.Parallel()

	const gap = "1 go files could not be read: boom"
	testCases := []struct {
		name  string
		after tree
		want  []string
	}{
		{
			name: "an old finding left in the list is explained", after: tree{"a.go": "bad\n\n"},
			want: []string{"the merge base, so an old finding may be listed as new: " + gap},
		},
		{name: "a clean head needs no base", after: tree{"a.go": "good\n"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo, _ := openWith(t, tree{"a.go": "bad\n"}, testCase.after)
			judge := badLines(t)
			status, err := repo.WorktreeStatus()
			if err != nil {
				t.Fatalf("WorktreeStatus: %v", err)
			}
			req := governance.Request{Scope: governance.ScopeChanged, Status: &status}
			unread := func(governance.Repository, governance.Request) findings.Report {
				return findings.Report{Gaps: []string{gap}}
			}
			result, err := Comparison{Home: repo, Commit: "HEAD", Analyze: unread}.New(
				req, judge(repo, req),
			)
			if err != nil {
				t.Fatalf("New(): %v", err)
			}
			if !slices.Equal(result.Report.Gaps, testCase.want) {
				t.Errorf("Gaps = %q, want %q", result.Report.Gaps, testCase.want)
			}
		})
	}
}
