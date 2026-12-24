package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

func writeConfig(tb testing.TB, path, body string) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		tb.Fatalf("write %s: %v", path, err)
	}
}

func layeredFixture(tb testing.TB) (fixture, Collaborators) {
	tb.Helper()
	const (
		printUserConfig = "version: 1\ngate:\n  steps:\n" +
			"    - {id: check-tools, kind: validate, run: [go, version]}\n"
		printProjectConfig = "version: 1\ngate:\n  target: main\n"
		printPrivateConfig = "version: 1\ngate:\n  parallel: 2\n  memory_max: 6G\n  steps:\n" +
			"    - id: extra-lint\n      kind: lint\n      run: [go, vet, ./...]\n" +
			"      env: [\"GOFLAGS=-trimpath -tags=demo\", \"API_TOKEN=abc123\"]\n"
	)
	fix := newFixture(tb)
	commitFile(tb, fix.featDir, "go.mod", "module example.test/demo\n\ngo 1.27\n")
	userDir := tb.TempDir()
	writeConfig(tb, loader.UserFile(userDir), printUserConfig)
	writeConfig(tb, filepath.Join(fix.featDir, ".pulsarules.yaml"), printProjectConfig)
	writeConfig(tb, filepath.Join(fix.mainDir, ".git", "pulsarules.yaml"), printPrivateConfig)
	collab := deps(&recorder{}, gatecfg.Entry{}, tb.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	collab.LoadConfig = realLoad(userDir)
	collab.Execute = refuseToExecute(tb)
	return fix, collab
}

func refuseToExecute(tb testing.TB) Executor {
	tb.Helper()
	rec := &recorder{}
	rec.decide = func(*recorder) report.Report {
		tb.Error("a printed plan must not execute anything")
		return report.Report{}
	}
	return rec.execute
}

func assertNothingWritten(tb testing.TB, fix fixture, collab Collaborators) {
	tb.Helper()
	logs := filepath.Join(fix.mainDir, ".git", "pulsarules")
	if _, err := os.Stat(logs); !errors.Is(err, os.ErrNotExist) {
		tb.Errorf("stat %s = %v, want no gate log directory", logs, err)
	}
	entries, err := os.ReadDir(collab.ScratchRoot)
	if err != nil || len(entries) != 0 {
		tb.Errorf("scratch = %v (%v), want it empty", entries, err)
	}
}

func golden(tb testing.TB, name string) string {
	tb.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		tb.Fatalf("read golden: %v", err)
	}
	return string(body)
}

func compactJSON(tb testing.TB, doc string) string {
	tb.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, []byte(doc)); err != nil {
		tb.Fatalf("not json: %v\n%s", err, doc)
	}
	return out.String()
}

func TestCommand_Run_PrintShowsThePlanAndItsOrigins(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name   string
		format string
		want   string
	}{
		{name: "as text", format: "text", want: "print_gate.txt"},
		{name: "as json", format: "json", want: "print_gate.json"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix, collab := layeredFixture(t)
			cmd := &Command{}
			rest := parse(
				t, cmd, "--project", fix.featDir, "--print", "--format", testCase.format,
				"--skip", "leak", "--fail-on", "warning",
			)
			var out bytes.Buffer
			if err := cmd.Run(context.Background(), &out, collab, rest); err != nil {
				t.Fatalf("Run: %v", err)
			}
			root, err := filepath.EvalSymlinks(fix.featDir)
			if err != nil {
				t.Fatalf("resolve the root: %v", err)
			}
			got := strings.ReplaceAll(out.String(), root, "<root>")
			want := golden(t, testCase.want)
			if testCase.format == "json" {
				got, want = compactJSON(t, got), compactJSON(t, want)
			}
			if got != want {
				t.Errorf("output =\n%s\nwant\n%s", got, want)
			}
			assertNothingWritten(t, fix, collab)
		})
	}
}

func TestCommand_Run_PrintExitsCleanWhenAStepCouldNotRun(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	entry := gatecfg.Entry{Steps: gatecfg.Steps{
		{ID: "missing", Kind: "lint", Run: []string{"no-such-tool-for-the-gate"}},
	}}
	rec := &recorder{}
	out, err := runGate(t, fix.featDir, rec, entry, "--print")
	if err != nil || rec.called != 0 {
		t.Fatalf("Run: err = %v, runs = %d, want no error and no run", err, rec.called)
	}
	if !strings.Contains(out, "tool missing: no-such-tool-for-the-gate") {
		t.Errorf("output lacks the reason:\n%s", out)
	}
}

func TestCommand_Run_PrintRefusesAnUnknownStep(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{}
	_, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}, "--print", "--skip", "nosuch")
	if !errors.Is(err, command.ErrUsage) || rec.called != 0 {
		t.Errorf("err = %v, runs = %d, want a usage error and no run", err, rec.called)
	}
}

func TestCommand_Run_PrintMasksSecrets(t *testing.T) {
	t.Parallel()
	entry := gatecfg.Entry{Steps: gatecfg.Steps{{
		ID: "deploy-check", Kind: "lint",
		Run: []string{"go", "vet", "--api-key=hush-arg", "https://u:hush-argurl@h/x"},
		Env: []string{
			"DATABASE_URL=postgres://u:hush-url@h/db", "PGPASS=hush-pg", "SMTP_PASS=hush-smtp",
			"DB_PASSWORD=hush-pwd", "APP_SECRET=hush-secret", "API_TOKEN=first hush-spaced",
			"AWS_ACCESS_KEY_ID=hush-aws", "AWS_SESSION=hush-session", "AUTH_HEADER=hush-auth",
			"SIGNING_KEY=hush-key", "SERVICE_DSN=hush-dsn", "SENHA=hush-senha", "GH_PAT=hush-pat",
			"PATH_HINT=visible",
		},
	}}, Disable: []gatecfg.Disabled{{ID: "deploy-check", Reason: "PGPASS=hush-reason"}}}
	testCases := []struct {
		name   string
		format string
	}{
		{name: "as text", format: "text"},
		{name: "as json", format: "json"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			out, err := runGate(
				t, fix.featDir, &recorder{}, entry, "--print", "--format", testCase.format,
			)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if strings.Contains(out, "hush") {
				t.Errorf("output leaks a secret:\n%s", out)
			}
			for _, shown := range []string{"postgres://u:[redacted]@h/db", "PATH_HINT=visible"} {
				if !strings.Contains(out, shown) {
					t.Errorf("output lacks %q:\n%s", shown, out)
				}
			}
		})
	}
}

func overrideRows(tb testing.TB, user, private string, ids ...string) ([]string, error) {
	tb.Helper()
	fix, collab := layeredFixture(tb)
	userDir := tb.TempDir()
	writeConfig(tb, loader.UserFile(userDir), user)
	writeConfig(tb, filepath.Join(fix.mainDir, ".git", "pulsarules.yaml"), private)
	collab.LoadConfig = realLoad(userDir)
	cmd := &Command{}
	rest := parse(tb, cmd, "--project", fix.featDir, "--print", "--format", "json")
	var out bytes.Buffer
	if err := cmd.Run(context.Background(), &out, collab, rest); err != nil {
		return nil, err
	}
	var plan printedPlan
	if err := json.Unmarshal(out.Bytes(), &plan); err != nil {
		tb.Fatalf("decode the printed plan: %v", err)
	}
	var rows []string
	for _, id := range ids {
		for _, step := range plan.Steps {
			if step.ID == id {
				rows = append(rows, fmt.Sprintf(
					"%s %s %q %q %v %q",
					step.ID, step.Status, step.Command, step.Env, step.Origin, step.Reason,
				))
			}
		}
	}
	return rows, nil
}

func TestCommand_Run_PrintAppliesTheOverrides(t *testing.T) {
	t.Parallel()
	const header = "version: 1\ngate:\n"
	testCases := []struct {
		name    string
		user    string
		private string
		ids     []string
		want    []string
	}{
		{
			name:    "a gate env reaches the steps from both files",
			user:    header + "  env: [A=user]\n",
			private: header + "  env: [B=private]\n",
			ids:     []string{"go-test"},
			want: []string{
				`go-test ready ["go" "test" "-p" "4" "-json" "./..."] ["A=user" "B=private"] ` +
					`[{profile } {user gate.env} {private gate.env}] ""`,
			},
		},
		{
			name: "steps without a kind adjust the profile from both files",
			user: header + "  steps:\n    - {id: go-test, args: [-race]}\n",
			private: header + "  steps:\n" +
				"    - {id: go-test, args: [-count=1], env: [DATABASE_PORT=1]}\n",
			ids: []string{"go-test"},
			want: []string{
				`go-test ready ["go" "test" "-p" "4" "-json" "-race" "-count=1" "./..."] ` +
					`["DATABASE_PORT=1"] ` +
					`[{profile } {user args} {private args} {private env}] ""`,
			},
		},
		{
			name: "a step with a kind replaces the profile and drops the lower adjustment",
			user: header + "  steps:\n    - {id: go-test, args: [-race]}\n",
			private: header + "  steps:\n" +
				"    - {id: go-test, kind: test, run: [go, test, ./...]}\n",
			ids: []string{"go-test"},
			want: []string{
				`go-test ready ["go" "test" "./..."] [] [{private }] ""`,
			},
		},
		{
			name:    "both files disable one step and the private reason shows",
			user:    header + "  disable: [{id: go-build, reason: slow here}]\n",
			private: header + "  disable: [{id: go-build, reason: tests compile it}]\n",
			ids:     []string{"go-build"},
			want: []string{
				`go-build skipped ["go" "build" "-o" "` + os.DevNull + `" "./..."] [] ` +
					`[{profile } {user disable} {private disable}] "disabled: tests compile it"`,
			},
		},
		{
			name:    "the private file adjusts a step the user file declares",
			user:    header + "  steps:\n    - {id: smoke, kind: test, run: [go, version]}\n",
			private: header + "  steps:\n    - {id: smoke, env: [A=1]}\n",
			ids:     []string{"smoke"},
			want: []string{
				`smoke ready ["go" "version"] ["A=1"] [{user } {private env}] ""`,
			},
		},
		{
			name:    "a disabled step shows its reason",
			user:    header + "  disable: [{id: go-build, reason: tests compile it}]\n",
			private: header,
			ids:     []string{"go-build"},
			want: []string{
				`go-build skipped ["go" "build" "-o" "` + os.DevNull + `" "./..."] [] ` +
					`[{profile } {user disable}] "disabled: tests compile it"`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := overrideRows(t, testCase.user, testCase.private, testCase.ids...)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("rows =\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestCommand_Run_RefusesAnOverrideOfAnUnknownStep(t *testing.T) {
	t.Parallel()
	const private = "version: 1\ngate:\n  disable: [{id: go-tset, reason: typo}]\n"
	_, err := overrideRows(t, "version: 1\n", private)
	if !errors.Is(err, command.ErrUnjudged) || !errors.Is(err, gateplan.ErrUnconfigured) {
		t.Fatalf("err = %v, want an unjudged unconfigured override", err)
	}
	if want := `no step "go-tset" (steps: go-build, go-test, go-lint, `; !strings.Contains(
		err.Error(), want,
	) {
		t.Errorf("err = %v, want it to list the valid ids", err)
	}
}

func TestCommand_Run_PrintShowsTheScope(t *testing.T) {
	t.Parallel()
	declared := gatecfg.Entry{Steps: gatecfg.Steps{
		{ID: "own-governance", Kind: "governance", Run: []string{"go", "version"}},
	}}
	testCases := []struct {
		name  string
		run   scopeRun
		entry gatecfg.Entry
		args  []string
		want  []string
		deny  string
	}{
		{
			name: "gate by default", run: gateAt,
			want: []string{", scope changed (profile)\n", "--scope changed --base main"},
		},
		{
			name: "gate by flag", run: gateAt, args: []string{"--scope", "full"},
			want: []string{", scope full (flag)\n", "--scope full --all-files"},
		},
		{
			name: "gate as json", run: gateAt, args: []string{"--format", "json"},
			want: []string{`"scope": "changed"`, `"scope_origin": "profile"`},
		},
		{
			name: "merge by default", run: mergeAt,
			want: []string{", scope full (profile)\n", "--scope full --all-files"},
		},
		{
			name: "a skipped governance", run: gateAt,
			args: []string{"--skip", "governance"}, deny: ", scope ",
		},
		{name: "a declared governance", run: gateAt, entry: declared, deny: ", scope "},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			args := append([]string{"--print"}, testCase.args...)
			out, err := testCase.run(t, fix, &recorder{}, testCase.entry, args...)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			for _, shown := range testCase.want {
				if !strings.Contains(out, shown) {
					t.Errorf("output lacks %q:\n%s", shown, out)
				}
			}
			if testCase.deny != "" && strings.Contains(out, testCase.deny) {
				t.Errorf("output has %q:\n%s", testCase.deny, out)
			}
		})
	}
}
