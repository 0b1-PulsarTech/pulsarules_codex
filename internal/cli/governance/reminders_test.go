package governance

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

//nolint:paralleltest // captureGovernanceRun swaps os.Stdout and os.Stderr.
func TestLooseDict_ByPreset(t *testing.T) {
	dir := writeReminderRepo(t, map[string]string{
		"pkg/a.go": "package demo\n\nfunc Fetch(id int) map[string]any { return nil }\n" +
			"\nfunc use() { _ = Fetch(0) }\n",
	}, true)
	testCases := []struct {
		name, preset string
		wantReminder bool
	}{
		{"minimal hides it", config.PresetMinimal, false},
		{"recommended hides it", config.PresetRecommended, false},
		{"strict lists it", config.PresetStrict, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			stdout, stderr, err := captureGovernanceRun(t, func() error {
				return runGovernanceCommand(
					t,
					dir,
					"--scope",
					"full",
					"--all-files",
					"--preset",
					testCase.preset,
				)
			})
			if err != nil {
				t.Fatalf(
					"governance --preset %s: %v\nstdout=%s\nstderr=%s",
					testCase.preset, err, stdout, stderr,
				)
			}
			text := stdout + stderr
			if !testCase.wantReminder {
				if text != "governance: no findings\n" {
					t.Fatalf("preset %s output = %q, want no findings", testCase.preset, text)
				}
				return
			}
			if !strings.Contains(text, "loose-dict") || !strings.Contains(text, "1 reminder(s)") {
				t.Fatalf("strict output lacks the reminder:\n%s", text)
			}
		})
	}
}

//nolint:paralleltest // captureGovernanceRun swaps os.Stdout and os.Stderr.
func TestMirroredIf_ByPreset(t *testing.T) {
	dir := writeReminderRepo(t, map[string]string{
		"pkg/a.go": "package demo\n\nfunc label(isOn bool) string {\n\tvar text string\n" +
			"\tif isOn {\n\t\ttext = \"a\"\n\t} else {\n\t\ttext = \"b\"\n\t}\n" +
			"\treturn text\n}\n\nfunc use() { _ = label(true) }\n",
	}, true)
	testCases := []struct {
		name, preset, flag string
		wantRule, lacks    string
	}{
		{name: "recommended hides it", preset: config.PresetRecommended, lacks: "mirrored-if"},
		{
			name: "recommended lists it on demand", preset: config.PresetRecommended,
			flag: "--reminders", wantRule: "mirrored-if",
		},
		{
			name: "strict says it once through control-flow", preset: config.PresetStrict,
			wantRule: "control-flow/else", lacks: "mirrored-if",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			args := []string{"--scope", "full", "--all-files", "--preset", testCase.preset}
			if testCase.flag != "" {
				args = append(args, testCase.flag)
			}
			stdout, stderr, err := captureGovernanceRun(t, func() error {
				return runGovernanceCommand(t, dir, args...)
			})
			if err != nil {
				t.Fatalf("governance %v: %v\nstdout=%s\nstderr=%s", args, err, stdout, stderr)
			}
			text := stdout + stderr
			if !strings.Contains(text, testCase.wantRule) {
				t.Errorf("output lacks %q:\n%s", testCase.wantRule, text)
			}
			if testCase.lacks != "" && strings.Contains(text, testCase.lacks) {
				t.Errorf("output holds %q:\n%s", testCase.lacks, text)
			}
		})
	}
}

func TestCommand_ListsReminders(t *testing.T) {
	t.Parallel()

	cmd := baselineCommand(t, "--reminders")
	if !cmd.listsReminders(config.PresetMinimal, governance.ScopeFull) {
		t.Fatal("--reminders did not turn listing on")
	}
	testCases := []struct {
		name   string
		cmd    Command
		preset string
		scope  governance.Scope
		want   bool
	}{
		{name: "recommended full", preset: config.PresetRecommended, scope: governance.ScopeFull},
		{name: "minimal full", preset: config.PresetMinimal, scope: governance.ScopeFull},
		{
			name: "strict full", preset: config.PresetStrict,
			scope: governance.ScopeFull, want: true,
		},
		{
			name: "strict changed", preset: config.PresetStrict,
			scope: governance.ScopeChanged, want: true,
		},
		{name: "strict commit", preset: config.PresetStrict, scope: governance.ScopeCommit},
		{name: "strict history", preset: config.PresetStrict, scope: governance.ScopeHistory},
		{
			name: "strict pre-push", cmd: Command{prePush: "origin"},
			preset: config.PresetStrict, scope: governance.ScopeFull,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.cmd.listsReminders(
				testCase.preset,
				testCase.scope,
			); got != testCase.want {
				t.Errorf("listsReminders() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func writeReminderRepo(t *testing.T, files map[string]string, commit bool) string {
	t.Helper()
	dir := t.TempDir()
	vcstest.Init(t, dir)
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if commit {
		vcstest.Git(t, dir, "add", "-A")
		vcstest.Git(t, dir, "commit", "-q", "-m", "base")
	}
	return dir
}

func runGovernanceCommand(t *testing.T, dir string, args ...string) error {
	t.Helper()
	cmd := New(flags.Environment{})
	fs := flag.NewFlagSet("governance", flag.ContinueOnError)
	cmd.Bind(fs)
	if err := fs.Parse(append([]string{"--project", dir}, args...)); err != nil {
		t.Fatalf("parse: %v", err)
	}
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	catalog, err := emoji.NewCatalog()
	if err != nil {
		t.Fatalf("emoji.NewCatalog: %v", err)
	}
	return cmd.Run(
		func() (*vcs.Repository, error) { return repo, nil },
		nil,
		func() (*emoji.Catalog, error) { return catalog, nil },
		func() *loader.Layered { return testLoader() },
	)
}

func captureGovernanceRun(
	t *testing.T,
	run func() error,
) (stdoutText, stderrText string, runErr error) {
	t.Helper()
	outFile, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatalf("create stdout: %v", err)
	}
	errFile, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatalf("create stderr: %v", err)
	}
	savedOut, savedErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outFile, errFile
	runErr = run()
	os.Stdout, os.Stderr = savedOut, savedErr
	if err = outFile.Close(); err != nil {
		t.Fatalf("close stdout: %v", err)
	}
	if err = errFile.Close(); err != nil {
		t.Fatalf("close stderr: %v", err)
	}
	stdoutBytes, err := os.ReadFile(outFile.Name())
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	stderrBytes, err := os.ReadFile(errFile.Name())
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}
	return string(stdoutBytes), string(stderrBytes), runErr
}

func TestCommand_RemindersStayOutOfTheBaseline(t *testing.T) {
	t.Parallel()
	dir := writeReminderRepo(t, map[string]string{
		".pulsarules.yaml": "version: 1\nanalyzers:\n  loose-dict:\n    severity: reminder\n" +
			"  lint-config-change:\n    enabled: false\n",
		"a.go": "package demo\n\nfunc Fetch(id int) map[string]any { return nil }\n" +
			"\nfunc use() { _ = Fetch(0) }\n",
	}, false)
	vcstest.Git(t, dir, "add", "-A")
	if err := runGovernanceCommand(
		t,
		dir,
		"--all-files",
		"--baseline",
		"write",
		"--apply",
		"--reminders",
	); err != nil {
		t.Fatalf("governance --baseline write: %v", err)
	}
	cmd := baselineCommand(t)
	file, found, err := cmd.loadBaseline(dir)
	if err != nil {
		t.Fatalf("load baseline: %v", err)
	}
	if !found || len(file.Entries) != 0 || file.Count != 0 {
		t.Fatalf("baseline entries = %d (count %d, found %v), want 0",
			len(file.Entries), file.Count, found)
	}
}

//nolint:paralleltest // captureGovernanceRun swaps os.Stdout and os.Stderr.
func TestCommand_ReminderIsNeverNew(t *testing.T) {
	dir := writeReminderRepo(t, map[string]string{
		".pulsarules.yaml":          "version: 1\nanalyzers:\n  loose-dict:\n    severity: reminder\n",
		".pulsarules-baseline.json": "{\"count\": 0, \"entries\": []}\n",
		"a.go":                      "package demo\n",
	}, true)
	if err := os.WriteFile(
		filepath.Join(dir, "a.go"),
		[]byte(
			"package demo\n\nfunc Fetch(id int) map[string]any { return nil }\n\nfunc use() { _ = Fetch(0) }\n",
		),
		0o600,
	); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
	stdout, stderr, err := captureGovernanceRun(t, func() error {
		return runGovernanceCommand(
			t,
			dir,
			"--scope",
			"changed",
			"--new-findings",
			"--base",
			"HEAD",
			"--reminders",
		)
	})
	if err != nil {
		t.Fatalf("governance --new-findings: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	text := stdout + stderr
	if !strings.Contains(text, "loose-dict") || !strings.Contains(text, "Fetch") {
		t.Fatalf("reminder not listed with --reminders:\n%s", text)
	}
	if strings.Contains(text, "new findings (the baseline fails on any new finding)") {
		t.Fatalf("reminder counted as a new finding:\n%s", text)
	}
	staleDocBaselineKeepsCountAndOrder(t)
}

func staleDocBaselineKeepsCountAndOrder(t *testing.T) {
	t.Helper()
	const config = "version: 1\nanalyzers:\n" +
		"  stale-doc:\n    params:\n      owners:\n" +
		"        - {code: [\"pkg/**\"], docs: [\"docs/a.md\"]}\n" +
		"  lint-config-change: {enabled: false}\n"
	dir := writeReminderRepo(t, map[string]string{
		".pulsarules.yaml":                      config,
		"docs/a.md":                             "# Page\n",
		"pkg/a.go":                              "package pkg\n\nfunc Old(in map[string]any) int { return len(in) }\n",
		".claude/skills/documentation/SKILL.md": "# documentation\n",
	}, false)
	if err := os.WriteFile(
		filepath.Join(dir, ".git", "info", "exclude"), []byte(".claude/\n"), 0o600,
	); err != nil {
		t.Fatalf("exclude skill fixture: %v", err)
	}
	vcstest.Git(t, dir, "add", "-A")
	vcstest.Git(t, dir, "commit", "-q", "-m", ":tada: feat: Start")
	if err := runGovernanceCommand(
		t, dir, "--all-files", "--scope", "full", "--baseline", "write", "--apply",
	); err != nil {
		t.Fatalf("baseline write: %v", err)
	}
	vcstest.Git(t, dir, "add", "-A")
	vcstest.Git(t, dir, "commit", "-q", "-m", ":wrench: chore: Baseline")
	if err := os.WriteFile(
		filepath.Join(dir, "pkg", "a.go"),
		[]byte("package pkg\n\nfunc Old(in map[string]any) int { return len(in) + 1 }\n"),
		0o600,
	); err != nil {
		t.Fatalf("write pkg/a.go: %v", err)
	}
	stdout, stderr, runErr := captureGovernanceRun(t, func() error {
		return runGovernanceCommand(t, dir, "--scope", "changed", "--reminders")
	})
	if runErr != nil {
		t.Fatalf("governance --scope changed: %v\nstdout=%s\nstderr=%s", runErr, stdout, stderr)
	}
	text := stdout + stderr
	if !strings.Contains(
		text, "governance: 1 new findings (the baseline fails on any new finding)",
	) {
		t.Fatalf("baseline count changed:\n%s", text)
	}
	stale, loose := strings.Index(text, "stale-doc"), strings.Index(text, "loose-dict")
	if stale < 0 || loose < 0 || stale > loose {
		t.Fatalf("stale-doc should stay before loose-dict:\n%s", text)
	}
}
