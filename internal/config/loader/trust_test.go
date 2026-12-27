//go:build unix

package loader

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type spawnProbe struct {
	root    string
	marker  string
	script  string
	userDir string
}

func newSpawnProbe(t *testing.T) spawnProbe {
	t.Helper()
	scratch := t.TempDir()
	probe := spawnProbe{
		root:    t.TempDir(),
		marker:  filepath.Join(scratch, "spawned"),
		script:  filepath.Join(scratch, "tool.sh"),
		userDir: t.TempDir(),
	}
	body := "touch '" + probe.marker + "'\necho '{\"version\":1,\"diagnostics\":[]}'\n"
	write(t, probe.script, body)
	write(t, filepath.Join(probe.root, "main.dart"), "void main() {}\n")
	probe.declare(t, "tool")
	return probe
}

func (probe spawnProbe) declare(t *testing.T, id string) {
	t.Helper()
	writeConfig(t, probe.root, doc(
		"delegated:",
		"  - id: "+id,
		"    format: dart-analyze-json",
		"    run: [sh, '"+probe.script+"']",
	))
}

func (probe spawnProbe) analyze(t *testing.T) []finding.Finding {
	t.Helper()
	file, err := New(registry.ConfigRules(), probe.userDir).Load(probe.root, "", "")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cfg, err := Build(file, "")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	skips := source.NewSkipSet(nil)
	listed := source.NewListedProvider(
		source.NewProvider(probe.root, skips), []string{"main.dart"}, skips,
	)
	ctx := &pass.Context{ProjectDir: probe.root, Config: cfg.Analysis(), Sources: listed}
	return command.NewAnalyzer(nil).Analyze(ctx)
}

func (probe spawnProbe) spawned(t *testing.T) bool {
	t.Helper()
	_, err := os.Stat(probe.marker)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat marker: %v", err)
	}
	if err == nil {
		if removeErr := os.Remove(probe.marker); removeErr != nil {
			t.Fatalf("remove marker: %v", removeErr)
		}
	}
	return err == nil
}

func (probe spawnProbe) grant(t *testing.T) {
	t.Helper()
	layered := New(registry.ConfigRules(), probe.userDir)
	plan, err := layered.TrustPlan(probe.root, "")
	if err != nil {
		t.Fatalf("trust plan: %v", err)
	}
	if err = layered.Grant(plan); err != nil {
		t.Fatalf("grant: %v", err)
	}
}

func heldIDs(findings []finding.Finding) []string {
	ids := make([]string, 0, len(findings))
	for _, hit := range findings {
		ids = append(ids, hit.AnalyzerID)
	}
	return ids
}

func TestLoad_UntrustedProjectCommandSpawnsNothing(t *testing.T) {
	t.Parallel()

	probe := newSpawnProbe(t)
	findings := probe.analyze(t)
	if probe.spawned(t) {
		t.Fatalf("an untrusted project command was spawned; findings = %+v", findings)
	}
	want := []string{command.ID + "/untrusted"}
	if got := heldIDs(findings); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestLoad_GrantRunsTheCommandUntilTheSetChanges(t *testing.T) {
	t.Parallel()

	probe := newSpawnProbe(t)
	probe.grant(t)
	if findings := probe.analyze(t); !probe.spawned(t) || len(findings) != 0 {
		t.Fatalf("a granted command did not run cleanly; findings = %v", heldIDs(findings))
	}
	probe.declare(t, "renamed")
	findings := probe.analyze(t)
	if probe.spawned(t) {
		t.Fatalf("a changed command set ran on an old grant; findings = %v", heldIDs(findings))
	}
	probe.grant(t)
	if findings = probe.analyze(t); !probe.spawned(t) {
		t.Fatalf("a re-granted command did not run; findings = %v", heldIDs(findings))
	}
}

func TestLoad_LocalLayersNeedNoGrant(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		place func(t *testing.T, probe spawnProbe)
	}{
		{
			name: "user layer",
			place: func(t *testing.T, probe spawnProbe) {
				t.Helper()
				dir := filepath.Join(probe.userDir, userDirName)
				if err := os.MkdirAll(dir, 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				moveConfig(t, probe.root, filepath.Join(dir, privateFileName))
			},
		},
		{
			name: "private layer",
			place: func(t *testing.T, probe spawnProbe) {
				t.Helper()
				vcstest.Git(t, probe.root, "init", "-q")
				moveConfig(t, probe.root, filepath.Join(probe.root, ".git", privateFileName))
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			probe := newSpawnProbe(t)
			testCase.place(t, probe)
			if findings := probe.analyze(t); !probe.spawned(t) || len(findings) != 0 {
				t.Fatalf("a local command did not run cleanly; findings = %v", heldIDs(findings))
			}
		})
	}
}

func moveConfig(t *testing.T, root, target string) {
	t.Helper()
	if err := os.Rename(filepath.Join(root, projectfile.Name), target); err != nil {
		t.Fatalf("move config: %v", err)
	}
}

func TestLoad_ExplicitFileTrust(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		isInside bool
		want     pass.CommandTrust
	}{
		{name: "outside the work tree", want: pass.TrustImplicit},
		{name: "inside the work tree", isInside: true, want: pass.TrustPending},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			probe := newSpawnProbe(t)
			explicit := filepath.Join(probe.root, projectfile.Name)
			if !testCase.isInside {
				explicit = filepath.Join(t.TempDir(), "explicit.yaml")
				moveConfig(t, probe.root, explicit)
			}
			layered := New(registry.ConfigRules(), probe.userDir)
			file, err := layered.Load(probe.root, explicit, "")
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if got := file.Delegated[0].Trust; got != testCase.want {
				t.Fatalf("trust = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestLoad_UnreadableTrustRecordIsReported(t *testing.T) {
	t.Parallel()

	probe := newSpawnProbe(t)
	probe.grant(t)
	record := filepath.Join(probe.userDir, userDirName, "trusted-commands.json")
	if err := os.Chmod(record, 0o000); err != nil {
		t.Fatalf("chmod record: %v", err)
	}
	if _, err := os.ReadFile(record); err == nil {
		t.Skip("the record stays readable to this user")
	}
	findings := probe.analyze(t)
	if probe.spawned(t) || len(findings) != 1 {
		t.Fatalf("findings = %+v, want one held report and no spawn", findings)
	}
	message := findings[0].Message
	isGeneric := strings.Contains(message, "not trusted (new or changed)")
	if !strings.Contains(message, "permission denied") ||
		strings.Contains(message, probe.userDir) ||
		isGeneric {
		t.Fatalf("message = %q, want the read error without the record path", message)
	}
}
