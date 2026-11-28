package commitorder

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type repoStub struct {
	commits  []vcs.Commit
	err      error
	gotRange *string
}

func (repo repoStub) RangeCommits(rng string) ([]vcs.Commit, error) {
	if repo.gotRange != nil {
		*repo.gotRange = rng
	}
	return repo.commits, repo.err
}

var (
	_ rangeReader = repoStub{}

	errGit = errors.New("git unavailable")
)

func commitOf(hash string, paths ...string) vcs.Commit {
	files := make([]vcs.NumstatEntry, len(paths))
	for idx, path := range paths {
		files[idx] = vcs.NumstatEntry{Path: path, Added: 1}
	}
	return vcs.Commit{Hash: hash + "0000000", Subject: "subject " + hash, Files: files}
}

func configured(params pass.ParamSet) *pass.Context {
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}}
}

type orderCase struct {
	name    string
	commits []vcs.Commit
	params  pass.ParamSet
	want    []string
}

func orderCases() []orderCase {
	workflow := commitOf("wf", ".github/workflows/ci.yml")
	agent := commitOf("ag", "CLAUDE.md", ".claude/settings.json")
	code := commitOf("cd", "main.go")
	mixed := commitOf("mx", ".github/workflows/ci.yml", "main.go")
	return []orderCase{
		{name: "empty range"},
		{name: "workflow alone", commits: []vcs.Commit{workflow}},
		{name: "code then workflow", commits: []vcs.Commit{code, workflow}},
		{name: "automation commits in a row", commits: []vcs.Commit{workflow, agent}},
		{
			name:    "workflow then code",
			commits: []vcs.Commit{workflow, code},
			want: []string{
				"commit wf00000 (subject wf) touches automation files but commit cd00000",
			},
		},
		{
			name:    "a mixed commit followed by code",
			commits: []vcs.Commit{mixed, code},
			want:    []string{"commit mx00000"},
		},
		{name: "a mixed commit last", commits: []vcs.Commit{code, mixed}},
		{
			name:    "each automation commit is reported once",
			commits: []vcs.Commit{workflow, code, agent, code},
			want:    []string{"commit wf00000", "commit ag00000"},
		},
	}
}

func configCases() []orderCase {
	workflow := commitOf("wf", ".github/workflows/ci.yml")
	code := commitOf("cd", "main.go")
	return []orderCase{
		{
			name:    "nested agent files count",
			commits: []vcs.Commit{commitOf("ns", "pkg/CLAUDE.md", "pkg/.claude/x.json"), code},
			want:    []string{"commit ns00000"},
		},
		{
			name:    "a root commit may mix automation and code",
			commits: []vcs.Commit{rootOf("rt", ".github/workflows/ci.yml", "main.go"), code},
		},
		{
			name:    "a later commit after the root is still judged",
			commits: []vcs.Commit{rootOf("rt", "main.go"), workflow, code},
			want:    []string{"commit wf00000"},
		},
		{
			name:    "automation is configurable",
			commits: []vcs.Commit{commitOf("dk", "Dockerfile"), code},
			params:  pass.ParamSet{ParamAutomation: []string{"Dockerfile"}},
			want:    []string{"commit dk00000"},
		},
		{
			name:    "a renamed automation file still counts",
			commits: []vcs.Commit{renamed(), code},
			want:    []string{"commit rn00000"},
		},
		{
			name:    "bad glob is reported",
			commits: []vcs.Commit{code},
			params:  pass.ParamSet{ParamAutomation: []string{"["}},
			want:    []string{`invalid automation pattern "["`},
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(orderCases(), configCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(repoStub{commits: testCase.commits}, "").
				Analyze(configured(testCase.params))
			assertMessages(t, got, testCase.want)
		})
	}
}

func rootOf(hash string, paths ...string) vcs.Commit {
	commit := commitOf(hash, paths...)
	commit.IsRoot = true
	return commit
}

func renamed() vcs.Commit {
	return vcs.Commit{Hash: "rn0000000", Subject: "move", Files: []vcs.NumstatEntry{
		{Path: "docs/ci.yml", OldPath: ".github/workflows/ci.yml"},
	}}
}

func TestAnalyze_Range(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		history string
		params  pass.ParamSet
		want    string
	}{
		{name: "defaults to the upstream", want: "@{upstream}..HEAD"},
		{
			name:   "param sets the range",
			params: pass.ParamSet{ParamRange: "dev..HEAD"},
			want:   "dev..HEAD",
		},
		{
			name: "the request range wins", history: "main..HEAD",
			params: pass.ParamSet{ParamRange: "dev..HEAD"}, want: "main..HEAD",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got string
			repo := repoStub{gotRange: &got}
			NewAnalyzer(repo, testCase.history).Analyze(configured(testCase.params))
			if got != testCase.want {
				t.Fatalf("range read = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_UnreadableRange(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		repo    rangeReader
		history string
		params  pass.ParamSet
		want    []string
	}{
		{name: "nil repo is silent"},
		{name: "default range with no upstream is silent", repo: repoStub{err: errGit}},
		{
			name:    "explicit range is an error",
			repo:    repoStub{err: errGit},
			history: "nope..HEAD",
			want:    []string{`cannot read the history range "nope..HEAD": git unavailable`},
		},
		{
			name:   "explicit range param is an error",
			repo:   repoStub{err: errGit},
			params: pass.ParamSet{ParamRange: "dev..HEAD"},
			want:   []string{`cannot read the history range "dev..HEAD": git unavailable`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.repo, testCase.history).Analyze(configured(testCase.params))
			if len(got) != len(testCase.want) {
				t.Fatalf("findings = %+v, want %q", got, testCase.want)
			}
			for idx, hit := range got {
				if !strings.Contains(hit.Message, testCase.want[idx]) ||
					hit.Severity != finding.SeverityError {
					t.Errorf("finding = %+v, want an error containing %q", hit, testCase.want[idx])
				}
			}
		})
	}
}

func assertMessages(t *testing.T, got []finding.Finding, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("findings = %+v, want %d matching %q", got, len(want), want)
	}
	for idx, hit := range got {
		if !strings.Contains(hit.Message, want[idx]) {
			t.Errorf("message = %q, want it to contain %q", hit.Message, want[idx])
		}
		if hit.Severity != finding.SeverityInfo {
			t.Errorf("severity = %v, want info", hit.Severity)
		}
	}
}
