package rootcommit

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type rootsStub struct {
	subjects   []string
	err        error
	shallow    bool
	shallowErr error
}

func (stub rootsStub) RootSubjects() ([]string, error) { return stub.subjects, stub.err }
func (stub rootsStub) IsShallow() (bool, error)        { return stub.shallow, stub.shallowErr }

var (
	_ rootReader = rootsStub{}

	errGit = errors.New("git unavailable")
)

func configured(subject any) *pass.Context {
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{ParamRootSubject: subject}},
	}}}
}

type rootCase struct {
	name    string
	repo    rootReader
	subject any
	want    []string
	info    []string
	secret  string
}

func shallowCases(want string) []rootCase {
	return []rootCase{
		{
			name: "shallow clone without a visible root", repo: rootsStub{shallow: true},
			subject: want, info: []string{"shallow clone, root not visible"},
		},
		{
			name: "shallow clone with a visible root", subject: want,
			repo: rootsStub{subjects: []string{want}, shallow: true},
		},
		{
			name: "shallow state unreadable reports", repo: rootsStub{shallowErr: errGit},
			subject: want, want: []string{"cannot read the shallow state"},
		},
		{
			name: "a wrong type is a config error", repo: rootsStub{subjects: []string{"x"}},
			subject: 42, want: []string{"root_subject must be a string"},
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	const want = ":ghost: Initial Commit"
	testCases := append(shallowCases(want), []rootCase{
		{
			name:    "idle without a subject",
			repo:    rootsStub{subjects: []string{"anything"}},
			subject: "",
		},
		{name: "matching root", repo: rootsStub{subjects: []string{want}}, subject: want},
		{
			name:    "wrong root",
			repo:    rootsStub{subjects: []string{"first commit"}},
			subject: want,
			want:    []string{"root commit subject does not match the configured value"},
		},
		{
			name: "the actual subject is never echoed", subject: want,
			repo:   rootsStub{subjects: []string{"Start the zorblax portal"}},
			want:   []string{"root commit subject does not match the configured value"},
			secret: "zorblax",
		},
		{
			name: "second root is judged too", repo: rootsStub{subjects: []string{want, "other"}},
			subject: want, want: []string{"does not match the configured value"},
		},
		{name: "no commits yet", repo: rootsStub{}, subject: want},
		{
			name: "git failure reports", repo: rootsStub{err: errGit}, subject: want,
			want: []string{"cannot read the root commits"},
		},
		{name: "nil repo is idle", subject: want},
	}...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.repo).Analyze(configured(testCase.subject))
			var errs, infos []finding.Finding
			for _, each := range got {
				if each.Severity == finding.SeverityInfo {
					infos = append(infos, each)
					continue
				}
				errs = append(errs, each)
				if testCase.secret != "" &&
					strings.Contains(each.Message+each.Suggestion+each.File, testCase.secret) {
					t.Fatalf("finding echoes the actual subject: %+v", each)
				}
				if text, isText := testCase.subject.(string); isText && text != "" &&
					strings.Contains(each.Message+each.Suggestion, text) {
					t.Fatalf("finding echoes the configured subject: %+v", each)
				}
			}
			requireMessages(t, finding.SeverityError, errs, testCase.want)
			requireMessages(t, finding.SeverityInfo, infos, testCase.info)
		})
	}
}

func requireMessages(
	t *testing.T,
	severity finding.Severity,
	got []finding.Finding,
	want []string,
) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%v findings = %v, want %q", severity, got, want)
	}
	for idx, each := range got {
		if each.Severity != severity || !strings.Contains(each.Message, want[idx]) {
			t.Fatalf("finding %d = %+v, want %v containing %q", idx, each, severity, want[idx])
		}
	}
}

func TestAnalyze_GitFailureNeverEchoesGitOutput(t *testing.T) {
	t.Parallel()

	fatal := errors.New("fatal: bad object in 'feat/zorblax-y'")
	testCases := []struct {
		name string
		repo rootsStub
	}{
		{"root commits", rootsStub{err: fatal}},
		{"shallow state", rootsStub{shallowErr: fatal}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.repo).Analyze(configured("root"))
			if len(got) != 1 {
				t.Fatalf("findings = %v, want the failure reported", got)
			}
			all := got[0].Message + got[0].Suggestion + got[0].File
			if strings.Contains(strings.ToLower(all), "zorblax") || strings.Contains(all, "fatal") {
				t.Fatalf("finding echoes git output: %q", all)
			}
		})
	}
}
