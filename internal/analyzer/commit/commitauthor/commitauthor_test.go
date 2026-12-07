package commitauthor

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type repoStub struct {
	messages   []vcs.Message
	rangeErr   error
	email      string
	emailErr   error
	committer  string
	commitErr  error
	merging    bool
	mergingErr error
	unstaged   bool
	stagedErr  error
}

func (stub repoStub) RangeMessages(string) ([]vcs.Message, error) {
	return stub.messages, stub.rangeErr
}
func (stub repoStub) AuthorEmail() (string, error) { return stub.email, stub.emailErr }

func (stub repoStub) CommitterEmail() (string, error) {
	if stub.committer == "" {
		return owner, stub.commitErr
	}
	return stub.committer, stub.commitErr
}
func (stub repoStub) IsMerging() (bool, error) { return stub.merging, stub.mergingErr }

func (stub repoStub) StagedNumstat() ([]vcs.NumstatEntry, error) {
	if stub.unstaged {
		return nil, stub.stagedErr
	}
	return []vcs.NumstatEntry{{Path: "a.txt"}}, stub.stagedErr
}

var (
	_ identityReader = repoStub{}

	errGit = errors.New("git unavailable")
)

func configured(email any) *pass.Context {
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{ParamExpectedEmail: email}},
	}}}
}

func authored(emails ...string) []vcs.Message {
	out := make([]vcs.Message, len(emails))
	for idx, email := range emails {
		out[idx] = vcs.Message{
			Hash:      "abcdef1234",
			Author:    vcs.Signature{Email: email},
			Committer: vcs.Signature{Email: owner},
		}
	}
	return out
}

const owner = "dev@example.test"

type authorCase struct {
	name    string
	repo    identityReader
	history string
	email   any
	want    []string
	msg     string
	secret  string
}

func rangeCases(owner string) []authorCase {
	return []authorCase{
		{"range all match", repoStub{messages: authored(owner, owner)}, "a..b", owner, nil, "", ""},
		{
			"range one differs",
			repoStub{messages: authored(owner, "a@work.test")},
			"a..b", owner,
			[]string{"commit abcdef1 author email does not match the configured value"},
			"", "work.test",
		},
		{
			"range committer differs",
			repoStub{messages: []vcs.Message{
				{
					Hash:      "abcdef1234",
					Author:    vcs.Signature{Email: owner},
					Committer: vcs.Signature{Email: "ops@work.test"},
				},
			}},
			"a..b", owner,
			[]string{"commit abcdef1 committer email does not match the configured value"},
			"", "work.test",
		},
		{
			"range unreadable reports",
			repoStub{rangeErr: errGit},
			"a..b", owner,
			[]string{`cannot read the history range "a..b"`},
			"", "",
		},
	}
}

func identityCases(owner string) []authorCase {
	return []authorCase{
		{"idle without an email", repoStub{email: "x@y.test"}, "", "", nil, "", ""},
		{"nil repo is idle", nil, "", owner, nil, "", ""},
		{"commit matches", repoStub{email: owner}, "", owner, nil, "", ""},
		{
			"commit matches ignoring case",
			repoStub{email: "Dev@Example.test"},
			"", owner, nil, "", "",
		},
		{
			"commit differs",
			repoStub{email: "a@work.test"},
			"",
			owner,
			[]string{"author email does not match the configured value"},
			"", "work.test",
		},
		{
			"committer differs",
			repoStub{email: owner, committer: "ops@work.test"},
			"", owner,
			[]string{"committer email does not match the configured value"},
			"", "work.test",
		},
		{
			"committer unreadable is silent",
			repoStub{email: owner, commitErr: errGit},
			"", owner, nil, "", "",
		},
		{
			"nothing staged is silent",
			repoStub{email: "a@work.test", unstaged: true},
			"", owner, nil, "", "",
		},
		{
			"nothing staged is judged from the commit-msg hook",
			repoStub{email: "a@work.test", unstaged: true},
			"", owner,
			[]string{"author email does not match the configured value"},
			":memo: docs: Empty", "work.test",
		},
		{
			"staged state unreadable is silent",
			repoStub{email: "a@work.test", unstaged: true, stagedErr: errGit},
			"", owner, nil, "", "",
		},
		{
			"a wrong type is a config error",
			repoStub{email: "a@work.test"},
			"",
			[]string{owner},
			[]string{"expected_email must be a string"},
			"", "",
		},
		{
			"merge in progress is not judged",
			repoStub{email: "a@work.test", merging: true},
			"",
			owner,
			nil, "", "",
		},
		{"identity unreadable is silent", repoStub{emailErr: errGit}, "", owner, nil, "", ""},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := append(identityCases(owner), rangeCases(owner)...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := configured(testCase.email)
			ctx.CommitMsg = testCase.msg
			got := NewAnalyzer(testCase.repo, testCase.history).Analyze(ctx)
			if len(got) != len(testCase.want) {
				t.Fatalf("findings = %v, want %q", got, testCase.want)
			}
			for idx, each := range got {
				requireNoEcho(t, testCase, each)
				if each.Severity != finding.SeverityError ||
					!strings.Contains(each.Message, testCase.want[idx]) {
					t.Fatalf(
						"finding %d = %+v, want error containing %q",
						idx,
						each,
						testCase.want[idx],
					)
				}
			}
		})
	}
}

func requireNoEcho(t *testing.T, testCase authorCase, each finding.Finding) {
	t.Helper()
	shown := each.Message + each.Suggestion + each.File
	if text, isText := testCase.email.(string); isText && text != "" &&
		strings.Contains(shown, text) {
		t.Fatalf("finding echoes the configured email: %+v", each)
	}
	if testCase.secret != "" && strings.Contains(shown, testCase.secret) {
		t.Fatalf("finding echoes the actual email: %+v", each)
	}
}

func TestAnalyze_GitFailureNeverEchoesGitOutput(t *testing.T) {
	t.Parallel()

	fatal := errors.New("fatal: no upstream configured for branch 'feat/zorblax-y'")
	got := NewAnalyzer(repoStub{rangeErr: fatal}, "@{u}..HEAD").Analyze(configured(owner))
	if len(got) != 1 {
		t.Fatalf("findings = %v, want the failure reported", got)
	}
	all := got[0].Message + got[0].Suggestion + got[0].File
	if strings.Contains(strings.ToLower(all), "zorblax") || strings.Contains(all, "fatal") {
		t.Fatalf("finding echoes git output: %q", all)
	}
}
