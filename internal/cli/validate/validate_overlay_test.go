package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func writeBrokenOverlay(tb testing.TB, dir, composedRule string) {
	tb.Helper()

	files := map[string]string{
		"overlay.yaml": "name: acme\nversion: 1\n",
		"standards/skills.yaml": "skills:\n  - id: acme-ops\n    name: Acme ops\n" +
			"    description: Acme operations.\n    compose_rules:\n      - " + composedRule + "\n",
		"standards/skills/acme-ops.md": "---\nid: acme-ops\nname: Acme ops\n---\n\nUse the acme tracker whenever a task reaches an acme owned system, and confirm the target environment before acting on it.\n",
	}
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

func loadKnowledge(tb testing.TB) (*knowledge.Index, templates.Set, *render.Renderer) {
	tb.Helper()

	idx, assets, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	rnd, err := render.NewRenderer(
		assets, render.WithAnalyzerLanguages(registry.AnalyzerLanguages),
	)
	if err != nil {
		tb.Fatalf("NewRenderer: %v", err)
	}
	return idx, assets, rnd
}

func TestCommand_RunWithOverlay(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		rule    string
		wantErr bool
	}{
		{"overlay composing a public rule", "naming", false},
		{"overlay composing an unknown rule", "no-such-rule", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			overlayDir := t.TempDir()
			writeBrokenOverlay(t, overlayDir, testCase.rule)
			idx, assets, rnd := loadKnowledge(t)
			cmd := &Command{env: flags.Environment{}, overlays: []string{overlayDir}}

			err := cmd.Run(idx, assets, rnd, "")
			if testCase.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "validation failed") {
				t.Errorf("err = %v, want a validation failure", err)
			}
		})
	}
}

func TestCommand_RunWithSubagentOverlay(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		agent   string
		wantErr string
	}{
		{
			"valid agent",
			"---\nid: acme-scribe\nname: Scribe\ndescription: Writes acme notes.\ntier: fast\naccess: plan-file\nmcp: []\ncompose_rules: [subagent-contract]\n---\n\n## Return contract\n\nStatus PASS, ISSUES or BLOCKED, then the notes.\n",
			"",
		},
		{
			"unknown key",
			"---\nid: acme-scribe\nname: Scribe\nteir: fast\n---\n\n## Return contract\n",
			"teir",
		},
		{
			"body too large to render",
			"---\nid: acme-scribe\nname: Scribe\ndescription: Writes acme notes.\ntier: fast\naccess: plan-file\n---\n\n## Return contract\n\n" + strings.Repeat(
				"Return the notes.\n",
				1500,
			),
			"validation failed",
		},
		{"failing check", "---\nid: acme-scribe\nname: Scribe\n---\n\nbody\n", "validation failed"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			overlayDir := t.TempDir()
			writeBrokenOverlay(t, overlayDir, "naming")
			path := filepath.Join(overlayDir, "standards", "subagents", "acme-scribe.md")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(path, []byte(testCase.agent), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			idx, assets, rnd := loadKnowledge(t)
			cmd := &Command{env: flags.Environment{}, overlays: []string{overlayDir}}

			err := cmd.Run(idx, assets, rnd, "")
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want %q", err, testCase.wantErr)
			}
		})
	}
}

func TestCommand_RunWarnsOnStderrOnly(t *testing.T) {
	t.Parallel()

	overlayDir := t.TempDir()
	writeBrokenOverlay(t, overlayDir, "naming")
	rulePath := filepath.Join(overlayDir, "standards", "rules", "acme-local.md")
	if err := os.MkdirAll(filepath.Dir(rulePath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	rule := "---\nid: acme-local\nname: Acme local\ndescription: Acme local rule.\n---\n\n" +
		"# Acme local\n\n> Acme local rule.\n\n## Must\n\n1. Keep acme local.\n"
	if err := os.WriteFile(rulePath, []byte(rule), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	idx, assets, rnd := loadKnowledge(t)
	var stdout, stderr strings.Builder
	cmd := &Command{
		env: flags.Environment{}, overlays: []string{overlayDir}, stdout: &stdout, stderr: &stderr,
	}

	if err := cmd.Run(idx, assets, rnd, ""); err != nil {
		t.Fatalf("Run: %v\n%s", err, stderr.String())
	}
	if !strings.HasPrefix(stderr.String(), "warnings:\n") {
		t.Errorf("stderr = %.80q, want it to open with warnings:", stderr.String())
	}
	if strings.Contains(stdout.String(), "warnings:") {
		t.Errorf("stdout = %q, want no warnings", stdout.String())
	}
	if strings.Contains(stderr.String(), "acme-local") {
		t.Errorf("an overlay rule was reported as plain: %s", stderr.String())
	}
}
