package knowledge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoad_EmbeddedCountsAndTransclusionBodies(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	testCases := []struct {
		name      string
		got, want int
	}{
		{"rules", len(idx.Rules), 92},
		{"patterns", len(idx.Patterns), 36},
		{"workflows", len(idx.Workflows), 8},
		{"skills", len(idx.Skills), 68},
		{"subagents", len(idx.Subagents), 16},
	}
	for _, testCase := range testCases {
		if testCase.got != testCase.want {
			t.Errorf("%s: got %d, want %d", testCase.name, testCase.got, testCase.want)
		}
	}

	if _, ok := idx.Rule("errors"); !ok {
		t.Error("missing errors rule")
	}
	if body := idx.Body(KindRule, "errors"); !strings.Contains(body, `{{define "must"}}`) {
		t.Errorf("errors body missing a section define, got %q", body[:min(len(body), 80)])
	}
}

func TestLoad_BadRoot(t *testing.T) {
	t.Parallel()

	if _, _, err := Load(t.TempDir()); err == nil {
		t.Fatal("expected error loading from an empty root, got nil")
	}
}

func TestLoad_EveryWorkflowHasSteps(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, workflow := range idx.Workflows {
		if len(workflow.Steps) == 0 {
			t.Errorf("workflow %q has no steps", workflow.ID)
		}
	}
}

func writeFiles(tb testing.TB, root string, files map[string]string) {
	tb.Helper()

	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			tb.Fatalf("write %s: %v", path, err)
		}
	}
}

func validOverlayFiles() map[string]string {
	return map[string]string{
		"overlay.yaml": "name: acme\nversion: 1\nenv:\n  - ACME_TRACKER_URL\n",
		"standards/skills.yaml": "skills:\n  - id: acme-ops\n    name: Acme ops\n" +
			"    description: Acme operations.\n    compose_rules:\n      - naming\n",
		"standards/skills/acme-ops.md": "---\nid: acme-ops\nname: Acme ops\n---\n\nUse $ACME_TRACKER_URL when you reach the acme tracker, and read the composed rules before acting on any task.\n",
		"standards/references.yaml":    "references: []\n",
		"standards/workflows/acme-flow.md": "---\nid: acme-flow\nname: Acme flow\n" +
			"description: A flow.\n---\n\nbody\n",
	}
}

func TestLoadOverlay(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		mutate  func(files map[string]string)
		wantErr string
	}{
		{"valid overlay", func(map[string]string) {}, ""},
		{
			"missing manifest",
			func(files map[string]string) { delete(files, "overlay.yaml") },
			"overlay.yaml",
		},
		{"wrong version", func(files map[string]string) {
			files["overlay.yaml"] = "name: acme\nversion: 2\n"
		}, "version"},
		{"empty name", func(files map[string]string) {
			files["overlay.yaml"] = "name: \"\"\nversion: 1\n"
		}, "name"},
		{"env entry carrying a value", func(files map[string]string) {
			files["overlay.yaml"] = "name: acme\nversion: 1\nenv:\n  - KEY=secret\n"
		}, "variable name"},
		{"repeated env name", func(files map[string]string) {
			files["overlay.yaml"] = "name: acme\nversion: 1\nenv:\n  - ACME_TRACKER_URL\n" +
				"  - ACME_TRACKER_URL\n"
		}, ""},
		{"missing skills.yaml", func(files map[string]string) {
			delete(files, "standards/skills.yaml")
		}, "skills.yaml"},
		{"dispatch rows only", func(files map[string]string) {
			files["standards/router.yaml"] = "router:\n  dispatch:\n    - signal: acme\n" +
				"      skills: [acme-ops]\n"
		}, ""},
		{"router baseline", func(files map[string]string) {
			files["standards/router.yaml"] = "router:\n  baseline:\n    always:\n" +
				"      - skill: acme-ops\n"
		}, "overlays may only add dispatch rows"},
		{"router order", func(files map[string]string) {
			files["standards/router.yaml"] = "router:\n  order:\n    - skills: [acme-ops]\n"
		}, "overlays may only add dispatch rows"},
		{"profiles file", func(files map[string]string) {
			files["standards/profiles.yaml"] = "profiles:\n  - id: acme\n"
		}, "overlays may only add dispatch rows"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			files := validOverlayFiles()
			testCase.mutate(files)
			dir := t.TempDir()
			writeFiles(t, dir, files)

			got, err := LoadOverlay(dir)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadOverlay: %v", err)
			}
			if !got.Index.SkillExists("acme-ops") {
				t.Error("overlay skill acme-ops not loaded")
			}
			if !slices.Equal(got.Manifest.Env, []string{"ACME_TRACKER_URL"}) {
				t.Errorf("env = %v, want [ACME_TRACKER_URL]", got.Manifest.Env)
			}
		})
	}
}

func TestLoadOverlay_RefusesSymlinks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		link  func(dir, outside string) (path string)
		isDir bool
	}{
		{"symlinked rule file", func(dir, outside string) string {
			return filepath.Join(dir, "standards", "rules", "x.md")
		}, false},
		{"symlinked kind directory", func(dir, outside string) string {
			return filepath.Join(dir, "standards", "rules")
		}, true},
		{"symlinked sidecar", func(dir, outside string) string {
			return filepath.Join(dir, "standards", "skills", "acme-ops.md")
		}, false},
		{"symlinked standards directory", func(dir, outside string) string {
			return filepath.Join(dir, "standards")
		}, true},
		{"symlinked manifest", func(dir, outside string) string {
			return filepath.Join(dir, "overlay.yaml")
		}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, outside := t.TempDir(), t.TempDir()
			writeFiles(t, dir, validOverlayFiles())
			target := filepath.Join(outside, "target")
			writeFiles(t, outside, map[string]string{"target": "name: acme\nversion: 1\n"})
			if testCase.isDir {
				target = outside
			}
			path := testCase.link(dir, outside)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.RemoveAll(path); err != nil {
				t.Fatalf("remove: %v", err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Fatalf("symlink: %v", err)
			}

			_, err := LoadOverlay(dir)
			if err == nil || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("err = %v, want a symlink refusal", err)
			}
		})
	}
}

func TestLoad_PublicTreeNeedsEveryKindDirectory(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		missing string
	}{
		{"rules", "rules"},
		{"patterns", "patterns"},
		{"workflows", "workflows"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			dirs := []string{"rules", "patterns", "workflows"}
			for _, dir := range dirs {
				if dir == testCase.missing {
					continue
				}
				path := filepath.Join(root, "knowledge", "standards", dir)
				if err := os.MkdirAll(path, 0o755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			}
			writeFiles(t, filepath.Join(root, "knowledge", "standards"), map[string]string{
				"skills.yaml": "skills: []\n",
			})

			_, _, err := Load(root)
			if err == nil || !strings.Contains(err.Error(), testCase.missing) {
				t.Fatalf("err = %v, want a failure naming %q", err, testCase.missing)
			}
		})
	}
}

func TestLoad_LanguageSkillDescriptionsStayShort(t *testing.T) {
	t.Parallel()

	const maxBytes = 175
	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var tooLong []string
	for _, skill := range idx.SkillsOrdered() {
		if len(skill.Languages) > 0 && len(skill.Description) > maxBytes {
			tooLong = append(tooLong, skill.ID)
		}
	}
	if len(tooLong) > 0 {
		t.Errorf("language skills with a description over %d bytes: %v", maxBytes, tooLong)
	}
}
