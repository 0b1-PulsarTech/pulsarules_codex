package governance

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	delegated "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/formatdrift"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func branchCheckout(t *testing.T, trunk string) *vcs.Repository {
	t.Helper()

	dir := t.TempDir()
	write := func(name string) {
		if err := os.WriteFile(
			filepath.Join(dir, name),
			[]byte("package acme\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(message string) {
		vcstest.Git(t, dir, "add", "-A")
		vcstest.Git(
			t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.test",
			"commit", "-q", "-m", message,
		)
	}
	vcstest.Git(t, dir, "init", "-q", "-b", trunk)
	write("base.go")
	commit("base")
	vcstest.Git(t, dir, "checkout", "-q", "-b", "feat/acme")
	write("committed.go")
	commit("branch")
	write("dirty.go")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCommand_withChanges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		trunk string
		base  string
		req   governance.Request
		want  []string
		gaps  int
	}{
		{
			name: "changed reads the branch commits and the worktree", trunk: "main",
			req:  governance.Request{Scope: governance.ScopeChanged},
			want: []string{"committed.go", "dirty.go"},
		},
		{
			name: "without a trunk the unread commits are named", trunk: "work",
			req:  governance.Request{Scope: governance.ScopeChanged},
			want: []string{"dirty.go"}, gaps: 1,
		},
		{
			name: "an explicit base stands in for the trunk", trunk: "work", base: "work",
			req:  governance.Request{Scope: governance.ScopeChanged},
			want: []string{"committed.go", "dirty.go"},
		},
		{
			name: "full keeps its own file set", trunk: "main",
			req: governance.Request{Scope: governance.ScopeFull},
		},
		{
			name: "every file needs no change list", trunk: "main",
			req: governance.Request{Scope: governance.ScopeChanged, Files: governance.FileSetAll},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cmd := Command{changedLines: true, base: testCase.base}
			req, _, err := cmd.withChanges(testCase.req, branchCheckout(t, testCase.trunk))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			if req.Status != nil {
				for _, change := range req.Status.Changes {
					got = append(got, change.Path)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("changed files = %v, want %v", got, testCase.want)
			}
			if len(req.Gaps) != testCase.gaps {
				t.Errorf("gaps = %q, want %d", req.Gaps, testCase.gaps)
			}
			_, hasCommitted := (*req.Lines)["committed.go"]
			if hasCommitted != slices.Contains(testCase.want, "committed.go") {
				t.Errorf("lines = %v, want the branch commit only with a base", *req.Lines)
			}
		})
	}
}

func TestCommand_withChanges_UnknownBase(t *testing.T) {
	t.Parallel()

	cmd := Command{base: "no-such-ref"}
	req := governance.Request{Scope: governance.ScopeChanged}
	_, _, err := cmd.withChanges(req, branchCheckout(t, "main"))
	if !errors.Is(err, command.ErrUsage) || !errors.Is(err, vcs.ErrNoBase) {
		t.Fatalf("withChanges() err = %v, want a usage error for an unknown base", err)
	}
}

func TestCommand_checkBase(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cmd     Command
		scope   governance.Scope
		wantErr bool
	}{
		{name: "changed takes a base", cmd: Command{base: "main"}, scope: governance.ScopeChanged},
		{name: "no base", scope: governance.ScopeFull},
		{
			name:    "full has no base",
			cmd:     Command{base: "main"},
			scope:   governance.ScopeFull,
			wantErr: true,
		},
		{
			name: "every file has no base", cmd: Command{base: "main", allFiles: true},
			scope: governance.ScopeChanged, wantErr: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := testCase.cmd.checkBase(testCase.scope)
			if errors.Is(err, command.ErrUsage) != testCase.wantErr {
				t.Fatalf("checkBase() = %v, want usage error %v", err, testCase.wantErr)
			}
		})
	}
}

func TestCommand_checkPrePush(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cmd     Command
		scope   governance.Scope
		wantErr bool
	}{
		{name: "the hook's own flags", cmd: Command{prePush: "origin"}},
		{name: "without the flag anything goes", cmd: Command{rng: "a..b"}},
		{
			name: "a scope", cmd: Command{prePush: "origin"},
			scope: governance.ScopeChanged, wantErr: true,
		},
		{name: "a range", cmd: Command{prePush: "origin", rng: "a..b"}, wantErr: true},
		{name: "every file", cmd: Command{prePush: "origin", allFiles: true}, wantErr: true},
		{
			name:    "changed lines",
			cmd:     Command{prePush: "origin", changedLines: true},
			wantErr: true,
		},
		{
			name:    "a baseline rewrite",
			cmd:     Command{prePush: "origin", baseline: baselineOpts{mode: baselineWrite}},
			wantErr: true,
		},
		{name: "sarif", cmd: Command{prePush: "origin", format: formatSARIF}, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := testCase.cmd.checkPrePush(testCase.scope)
			if errors.Is(err, command.ErrUsage) != testCase.wantErr {
				t.Fatalf("checkPrePush() = %v, want usage error %v", err, testCase.wantErr)
			}
		})
	}
}

func TestWithoutBuildTools(t *testing.T) {
	t.Parallel()

	cfg := &config.GovernanceConfig{Analyzers: map[string]pass.AnalyzerConfig{
		golangcilint.ID: {Enabled: true},
	}}
	got := withoutBuildTools(cfg)

	testCases := []struct {
		name string
		id   string
		from *config.GovernanceConfig
		want bool
	}{
		{name: "lint is off in the copy", id: golangcilint.ID, from: got},
		{name: "delegated commands are off in the copy", id: delegated.ID, from: got},
		{name: "format drift is off in the copy", id: formatdrift.ID, from: got},
		{name: "the run's own config is untouched", id: golangcilint.ID, from: cfg, want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if isOn := testCase.from.Analyzers[testCase.id].Enabled; isOn != testCase.want {
				t.Errorf("enabled = %v, want %v", isOn, testCase.want)
			}
		})
	}
}
