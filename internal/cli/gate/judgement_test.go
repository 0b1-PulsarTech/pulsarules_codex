package gate

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
)

type scopeRun func(
	tb testing.TB, fix fixture, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error)

func gateAt(
	tb testing.TB, fix fixture, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error) {
	tb.Helper()
	return runGate(tb, fix.featDir, rec, entry, args...)
}

func mergeAt(
	tb testing.TB, fix fixture, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error) {
	tb.Helper()
	return runMergeRaw(tb, fix, rec, entry, append(args, "feat")...)
}

func governanceScope(plan gateplan.Plan) string {
	for _, step := range plan {
		if step.ID == "governance" {
			return step.Options["scope"]
		}
	}
	return ""
}

func TestCommand_Run_GovernanceScope(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		run  scopeRun
		args []string
		want string
	}{
		{name: "gate judges what changed", run: gateAt, want: "changed"},
		{
			name: "gate takes full on request", run: gateAt,
			args: []string{"--scope", "full"}, want: "full",
		},
		{
			name: "gate takes changed on request", run: gateAt,
			args: []string{"--scope", "changed"}, want: "changed",
		},
		{
			name: "merge judges the whole repository", run: mergeAt,
			args: []string{"--apply"}, want: "full",
		},
		{
			name: "merge accepts full on request", run: mergeAt,
			args: []string{"--apply", "--scope", "full"}, want: "full",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: passing()}
			out, err := testCase.run(t, fix, rec, gatecfg.Entry{}, testCase.args...)
			if err != nil {
				t.Fatalf("Run: %v\n%s", err, out)
			}
			if got := governanceScope(rec.plan); got != testCase.want {
				t.Errorf("governance scope = %q, want %q", got, testCase.want)
			}
			if line := "governance scope: " + testCase.want; !strings.Contains(out, line) {
				t.Errorf("report lacks %q:\n%s", line, out)
			}
		})
	}
}

func TestCommand_Run_ScopeRefusals(t *testing.T) {
	t.Parallel()
	declared := gatecfg.Entry{Steps: gatecfg.Steps{
		{ID: "own-governance", Kind: "governance", Run: []string{"go", "version"}},
	}}
	testCases := []struct {
		name  string
		run   scopeRun
		entry gatecfg.Entry
		args  []string
		want  string
	}{
		{
			name: "merge refuses changed", run: mergeAt,
			args: []string{"--apply", "--scope", "changed"}, want: "merge judges the whole",
		},
		{
			name: "a dry merge refuses changed", run: mergeAt,
			args: []string{"--scope", "changed"}, want: "merge judges the whole",
		},
		{
			name: "a printed merge refuses changed", run: mergeAt,
			args: []string{"--print", "--scope", "changed"}, want: "merge judges the whole",
		},
		{
			name: "gate refuses an unknown scope", run: gateAt,
			args: []string{"--scope", "everything"}, want: "--scope must be changed or full",
		},
		{
			name: "gate refuses a governance only scope", run: gateAt,
			args: []string{"--scope", "history"}, want: "--scope must be changed or full",
		},
		{
			name: "merge refuses an unknown scope", run: mergeAt,
			args: []string{"--scope", "everything"}, want: "--scope must be changed or full",
		},
		{
			name: "a declared governance step takes no scope", run: gateAt, entry: declared,
			args: []string{"--scope", "full"}, want: "no built-in governance step",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: passing()}
			_, err := testCase.run(t, fix, rec, testCase.entry, testCase.args...)
			if !errors.Is(err, command.ErrUsage) || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("err = %v, want a usage error saying %q", err, testCase.want)
			}
			if rec.called != 0 || backups(t, fix.mainDir) != "" {
				t.Errorf("runs = %d or backups written by a refused command", rec.called)
			}
		})
	}
}

func TestCommand_Run_DeferredLinters(t *testing.T) {
	t.Parallel()
	const line = "delegated linters left for merge or --scope full: "
	configured := []projectfile.DelegatedEntry{
		{ID: "proto-lint", Run: []string{"buf", "lint"}, Format: "sarif-2.1.0"},
	}
	testCases := []struct {
		name   string
		file   projectfile.File
		repo   []string
		args   []string
		want   string
		denied string
	}{
		{
			name: "the report names them", repo: []string{"run.sh", "db/migrations/1.sql"},
			want: line + "shellcheck, squawk\n",
		},
		{
			name: "the printed plan names them", repo: []string{"run.sh"},
			args: []string{"--print"}, want: line + "shellcheck\n",
		},
		{
			name: "the printed json names them", repo: []string{"run.sh"},
			args: []string{"--print", "--format", "json"},
			want: `"deferred_linters": "shellcheck"`,
		},
		{
			name: "a configured command is named", repo: []string{"run.sh"},
			file: projectfile.File{Delegated: configured}, want: line + "proto-lint, shellcheck\n",
		},
		{
			name: "a disabled linter is not named", repo: []string{"run.sh", "db/migrations/1.sql"},
			file: projectfile.File{Analyzers: map[string]projectfile.AnalyzerEntry{
				"shellcheck": {Enabled: new(false)},
			}},
			want: line + "squawk\n",
		},
		{
			name: "the delegated analyzer switched off defers nothing", repo: []string{"run.sh"},
			file: projectfile.File{Analyzers: map[string]projectfile.AnalyzerEntry{
				"delegated-command": {Enabled: new(false)},
			}},
			denied: line,
		},
		{
			name: "a full run runs them", repo: []string{"run.sh"},
			args: []string{"--scope", "full"}, denied: line,
		},
		{name: "a repository without linters", denied: line},
		{
			name: "a skipped governance defers nothing", repo: []string{"run.sh"},
			args: []string{"--skip", "governance"}, denied: line,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			for _, name := range testCase.repo {
				if err := os.MkdirAll(
					filepath.Join(fix.featDir, filepath.Dir(name)),
					0o750,
				); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				commitFile(t, fix.featDir, name, "x\n")
			}
			cmd := &Command{}
			rest := parse(t, cmd, append([]string{"--project", fix.featDir}, testCase.args...)...)
			collab := deps(&recorder{result: passing()}, gatecfg.Entry{}, t.TempDir())
			collab.OpenRepository = openAt(fix.featDir)
			collab.LoadConfig = func(string) (*projectfile.File, error) { return &testCase.file, nil }
			var out bytes.Buffer
			if err := cmd.Run(t.Context(), &out, collab, rest); err != nil {
				t.Fatalf("Run: %v\n%s", err, out.String())
			}
			if !strings.Contains(out.String(), testCase.want) {
				t.Errorf("output lacks %q:\n%s", testCase.want, out.String())
			}
			if testCase.denied != "" && strings.Contains(out.String(), testCase.denied) {
				t.Errorf("output has %q:\n%s", testCase.denied, out.String())
			}
		})
	}
}
