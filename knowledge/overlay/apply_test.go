package overlay

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func writeSkillOverlay(tb testing.TB, dir, skillID string) {
	tb.Helper()

	files := map[string]string{
		"overlay.yaml": "name: acme\nversion: 1\nenv:\n  - ACME_TRACKER_URL\n",
		"standards/skills.yaml": "skills:\n  - id: " + skillID + "\n    name: Acme\n" +
			"    description: Acme.\n",
		"standards/skills/" + skillID + ".md": "---\nid: " + skillID + "\nname: Acme\n---\n\nbody\n",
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

func TestApply(t *testing.T) {
	t.Parallel()

	good, clashing, broken := t.TempDir(), t.TempDir(), t.TempDir()
	cased, casedCopy := t.TempDir(), t.TempDir()
	writeSkillOverlay(t, good, "acme-ops")
	writeSkillOverlay(t, cased, "Go-Style")
	writeSkillOverlay(t, casedCopy, "ACME-OPS")
	writeSkillOverlay(t, clashing, "go-style")
	testCases := []struct {
		name    string
		specs   []string
		want    []string
		wantErr string
	}{
		{"no specs", nil, nil, ""},
		{"one overlay", []string{good}, []string{"acme"}, ""},
		{"same overlay twice is applied once", []string{good, good}, []string{"acme"}, ""},
		{"clash with a public skill", []string{clashing}, nil, "go-style"},
		{"id differing from a public one only by case", []string{cased}, nil, "Go-Style"},
		{"case clash between two overlays", []string{good, casedCopy}, nil, "ACME-OPS"},
		{"unloadable overlay", []string{broken}, nil, "overlay.yaml"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx, _, err := knowledge.Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			got, err := Apply(idx, testCase.specs, t.TempDir(), t.TempDir())
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if len(got) != len(testCase.want) {
				t.Fatalf("manifests = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSpecs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		flags  []string
		listed string
		want   []string
	}{
		{"flag values are trimmed", []string{" acme "}, "", []string{"acme"}},
		{"a blank flag value stays so Resolve refuses it", []string{" "}, "", []string{""}},
		{"flag repeats collapse", []string{"acme", " acme"}, "", []string{"acme"}},
		{"listed names add after flags", []string{"acme"}, "demo, acme,", []string{"acme", "demo"}},
		{"nothing", nil, "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Specs(testCase.flags, testCase.listed)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Specs = %q, want %q", got, testCase.want)
			}
		})
	}
}
