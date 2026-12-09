package trust

import (
	"bytes"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	record "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/trust"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const declared = "version: 1\ndelegated:\n" +
	"  - {id: lint, format: dart-analyze-json, run: [dart, analyze, \"--x=\\e[2J\"]}\n"

type project struct {
	root    string
	userDir string
}

func newProject(t *testing.T, content string) project {
	t.Helper()
	proj := project{root: t.TempDir(), userDir: t.TempDir()}
	if content != "" {
		path := filepath.Join(proj.root, ".pulsarules.yaml")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
	}
	return proj
}

func (proj project) run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := &Command{}
	fs := flag.NewFlagSet("trust", flag.ContinueOnError)
	cmd.Bind(fs)
	if err := fs.Parse(append([]string{"--project", proj.root}, args...)); err != nil {
		t.Fatalf("parse flags: %v", err)
	}
	noRepo := func() (*vcs.Repository, error) { return nil, vcs.ErrNoRepository }
	layered := func() *loader.Layered { return loader.New(registry.ConfigRules(), proj.userDir) }
	var out bytes.Buffer
	err := cmd.Run(&out, noRepo, layered)
	return out.String(), err
}

func (proj project) hasRecord(t *testing.T) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(proj.userDir, "pulsarules", record.FileName))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat record: %v", err)
	}
	return err == nil
}

func firstLine(text string) string {
	head, _, _ := strings.Cut(text, "\n")
	return head
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		content    string
		args       []string
		wantHead   string
		wantRecord bool
		wantErr    error
	}{
		{
			name: "dry by default", content: declared,
			wantHead: "status=untrusted candidates=1 applied=0",
		},
		{
			name: "explicit dry run", content: declared, args: []string{"--dry-run"},
			wantHead: "status=untrusted candidates=1 applied=0",
		},
		{
			name: "apply grants the set", content: declared, args: []string{"--apply"},
			wantHead: "status=untrusted candidates=1 applied=1", wantRecord: true,
		},
		{
			name:     "nothing declared",
			wantHead: "status=none candidates=0 applied=0",
		},
		{
			name: "both flags", content: declared, args: []string{"--apply", "--dry-run"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			proj := newProject(t, testCase.content)
			out, err := proj.run(t, testCase.args...)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got := firstLine(out); got != testCase.wantHead {
				t.Fatalf("head = %q, want %q\n%s", got, testCase.wantHead, out)
			}
			if got := proj.hasRecord(t); got != testCase.wantRecord {
				t.Fatalf("record written = %v, want %v", got, testCase.wantRecord)
			}
		})
	}
}

func TestCommand_RunShowsTheExactArgvSafely(t *testing.T) {
	t.Parallel()

	out, err := newProject(t, declared).run(t)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	want := `command id="lint" dir="" format="dart-analyze-json" run=["dart" "analyze" "--x=\x1b[2J"]`
	if !strings.Contains(out, want+"\n") || strings.ContainsRune(out, '\x1b') {
		t.Fatalf("out = %q, want the quoted line %q and no raw escape", out, want)
	}
}

func TestCommand_RunAppliesTheSetThePlanShowed(t *testing.T) {
	t.Parallel()

	proj := newProject(t, declared)
	if _, err := proj.run(t, "--apply"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	out, err := proj.run(t)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if got := firstLine(out); got != "status=trusted candidates=0 applied=0" {
		t.Fatalf("after apply head = %q", got)
	}
	changed := strings.Replace(declared, "analyze,", "analyze, --fatal-infos,", 1)
	path := filepath.Join(proj.root, ".pulsarules.yaml")
	if err = os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatalf("rewrite config: %v", err)
	}
	out, err = proj.run(t)
	if want := "status=changed candidates=1 applied=0"; err != nil || firstLine(out) != want {
		t.Fatalf("after change = %q, %v; want %q", firstLine(out), err, want)
	}
}

func TestCommand_RunGrantsAnExplicitConfigInTheWorkTree(t *testing.T) {
	t.Parallel()

	proj := newProject(t, "")
	explicit := filepath.Join(proj.root, "ci", "governance.yaml")
	if err := os.MkdirAll(filepath.Dir(explicit), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(explicit, []byte(declared), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	out, err := proj.run(t, "--config", explicit, "--apply")
	if want := "status=untrusted candidates=1 applied=1"; err != nil || firstLine(out) != want {
		t.Fatalf("apply = %q, %v; want %q", firstLine(out), err, want)
	}
	file, err := loader.New(registry.ConfigRules(), proj.userDir).Load(proj.root, explicit, "")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := file.Delegated[0].Trust; got != pass.TrustGranted {
		t.Fatalf("governance trust = %q, want %q", got, pass.TrustGranted)
	}
}

func TestCommand_RunStatesWhatAGrantPins(t *testing.T) {
	t.Parallel()

	out, err := newProject(t, declared).run(t)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"inside the work tree", "interpreter", "make", "go run"} {
		if !strings.Contains(out, want) {
			t.Fatalf("out = %q, want the pin limit naming %q", out, want)
		}
	}
}

func TestCommand_RunReportsAnUnreadableRecord(t *testing.T) {
	t.Parallel()

	proj := newProject(t, declared)
	if _, err := proj.run(t, "--apply"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	path := filepath.Join(proj.userDir, "pulsarules", record.FileName)
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod record: %v", err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("the record stays readable to this user")
	}
	out, err := proj.run(t)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out, "could not be read") || !strings.Contains(out, "permission denied") {
		t.Fatalf("out = %q, want the read error", out)
	}
}
