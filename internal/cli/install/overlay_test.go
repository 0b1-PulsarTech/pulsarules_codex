package install

import (
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func writeOverlay(tb testing.TB, dir, skillID string, extra map[string]string) {
	tb.Helper()

	files := map[string]string{
		"overlay.yaml": "name: acme\nversion: 1\nenv:\n  - ACME_TRACKER_URL\n",
		"standards/skills.yaml": "skills:\n  - id: " + skillID + "\n    name: Acme ops\n" +
			"    description: Acme operations.\n    compose_rules:\n      - naming\n",
		"standards/skills/" + skillID + ".md": "---\nid: " + skillID +
			"\nname: Acme ops\n---\n\nRead $ACME_TRACKER_URL.\n",
	}
	maps.Copy(files, extra)
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			tb.Fatalf("write %s: %v", path, err)
		}
	}
}

func overlayCommand(project, skill string, overlays ...string) *Command {
	return &Command{
		project:    project,
		skills:     []string{skill},
		overlays:   overlays,
		noHooks:    true,
		noMCP:      true,
		noGitHooks: true,
		languages:  []string{"go"},
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OverlaySkillInstallsAndRenders(t *testing.T) {
	overlayDir, project := t.TempDir(), t.TempDir()
	writeOverlay(t, overlayDir, "acme-ops", nil)

	wired := testWiring(t)
	var runErr error
	captureStreams(t, func() {
		runErr = wired.run(overlayCommand(project, "acme-ops", overlayDir))
	})
	if runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}
	raw, err := os.ReadFile(filepath.Join(project, ".claude", "skills", "acme-ops", "SKILL.md"))
	if err != nil {
		t.Fatalf("overlay skill not rendered: %v", err)
	}
	if !strings.Contains(string(raw), "ACME_TRACKER_URL") {
		t.Errorf("rendered skill = %q, want the overlay body", raw)
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OverlayFromEnvironmentList(t *testing.T) {
	configDir, project := t.TempDir(), t.TempDir()
	writeOverlay(t, filepath.Join(configDir, "pulsarules", "overlays", "demo"), "acme-ops", nil)
	cmd := overlayCommand(project, "acme-ops")
	cmd.env = flags.Environment{UserConfigDir: configDir, Overlays: " demo ,"}

	wired := testWiring(t)
	var runErr error
	captureStreams(t, func() { runErr = wired.run(cmd) })
	if runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}
	if _, err := os.Stat(filepath.Join(project, ".claude", "skills", "acme-ops")); err != nil {
		t.Errorf("overlay named by the environment not installed: %v", err)
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OverlayRefusals(t *testing.T) {
	configDir, project := t.TempDir(), t.TempDir()
	inside := filepath.Join(project, "overlay")
	writeOverlay(t, inside, "acme-ops", nil)
	duplicate := t.TempDir()
	writeOverlay(t, duplicate, "go-style", nil)

	testCases := []struct {
		name    string
		spec    string
		skill   string
		wantErr string
	}{
		{"duplicate id", duplicate, "go-style", `duplicate skill id "go-style"`},
		{"dir inside the project", inside, "acme-ops", "inside the project"},
		{
			"missing name", "nope", "acme-ops",
			filepath.Join(configDir, "pulsarules", "overlays", "nope"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cmd := overlayCommand(project, testCase.skill, testCase.spec)
			cmd.env = flags.Environment{UserConfigDir: configDir}

			wired := testWiring(t)
			var runErr error
			captureStreams(t, func() { runErr = wired.run(cmd) })
			if runErr == nil || !strings.Contains(runErr.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", runErr, testCase.wantErr)
			}
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OverlayCopiesMarkdownOnly(t *testing.T) {
	overlayDir, project := t.TempDir(), t.TempDir()
	writeOverlay(t, overlayDir, "acme-ops", map[string]string{
		"tool.sh":                            "#!/bin/sh\necho hi\n",
		"standards/skills/helper.py":         "print('hi')\n",
		"standards/skills/__pycache__/h.pyc": "bytecode",
		"standards/workflows/notes.txt":      "notes",
	})

	wired := testWiring(t)
	var runErr error
	captureStreams(t, func() {
		runErr = wired.run(overlayCommand(project, "acme-ops", overlayDir))
	})
	if runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}
	banned := []string{".sh", ".py", ".pyc", ".txt", "overlay.yaml"}
	walkErr := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		for _, suffix := range banned {
			if strings.HasSuffix(entry.Name(), suffix) {
				t.Errorf("non-markdown overlay file copied: %s", path)
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("walk project: %v", walkErr)
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr, t.Setenv bars Parallel.
func TestRun_OverlayWarnsOnUnsetEnvVariable(t *testing.T) {
	testCases := []struct {
		name     string
		value    string
		wantWarn bool
	}{
		{"unset variable", "", true},
		{"set variable", "https://tracker.example.test", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			overlayDir, project := t.TempDir(), t.TempDir()
			writeOverlay(t, overlayDir, "acme-ops", nil)
			t.Setenv("ACME_TRACKER_URL", testCase.value)

			wired := testWiring(t)
			var runErr error
			stdout, stderr := captureStreams(t, func() {
				runErr = wired.run(overlayCommand(project, "acme-ops", overlayDir))
			})
			if runErr != nil {
				t.Fatalf("Run: %v", runErr)
			}
			if got := strings.Contains(stderr, "ACME_TRACKER_URL"); got != testCase.wantWarn {
				t.Errorf(
					"warning present = %v, want %v; stderr = %q",
					got,
					testCase.wantWarn,
					stderr,
				)
			}
			if strings.Contains(stdout+stderr, testCase.value) && testCase.value != "" {
				t.Errorf("output leaked the variable value")
			}
		})
	}
}

func TestApplyOverlays_GlobalSkipsTheInsideCheck(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	overlayDir := filepath.Join(home, ".config", "pulsarules", "overlays", "acme")
	writeOverlay(t, overlayDir, "acme-ops", nil)
	testCases := []struct {
		name    string
		global  bool
		wantErr string
	}{
		{"global install under home", true, ""},
		{"project install over the overlay", false, "inside the project"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx, _, err := knowledge.Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			cmd := &Command{global: testCase.global, overlays: []string{overlayDir}}

			err = applyOverlays(cmd, home, idx, io.Discard)
			if testCase.wantErr == "" && err != nil {
				t.Fatalf("applyOverlays: %v", err)
			}
			if testCase.wantErr != "" &&
				(err == nil || !strings.Contains(err.Error(), testCase.wantErr)) {
				t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
			}
		})
	}
}
