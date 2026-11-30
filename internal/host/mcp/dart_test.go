package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func TestGenerateDartSkill(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		templates fstest.MapFS
		wantErr   string
		wantText  string
	}{
		{
			"writes the header",
			fstest.MapFS{"skills/dart-navigation.header.md": {Data: []byte("# Dart navigation\n")}},
			"",
			"# Dart navigation",
		},
		{"missing header", fstest.MapFS{}, "read dart-navigation header template", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			skillsDir := t.TempDir()
			_, err := GenerateDartSkill(testCase.templates, skillsDir, gitignore.ModeGitignore)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("GenerateDartSkill err = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("GenerateDartSkill: %v", err)
			}
			//nolint:gosec // temp dir.
			raw, readErr := os.ReadFile(filepath.Join(skillsDir, "dart-navigation", "SKILL.md"))
			if readErr != nil {
				t.Fatalf("read generated skill: %v", readErr)
			}
			if !strings.Contains(string(raw), testCase.wantText) {
				t.Errorf("generated skill = %q, want it to contain %q", raw, testCase.wantText)
			}
		})
	}
}

func TestDartOnPath_Absent(t *testing.T) {
	t.Setenv("PATH", "")
	if DartOnPath() {
		t.Error("DartOnPath() = true with empty PATH, want false")
	}
}
