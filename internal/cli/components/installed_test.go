package components

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestInstalledSkills(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	for _, rel := range []string{
		".claude/skills/commits/SKILL.md",
		".claude/skills/go-style/SKILL.md",
		".claude/skills/stray/notes.txt",
		".agents/skills/project-router/SKILL.md",
		".agents/skills/commits/SKILL.md",
	} {
		path := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	testCases := []struct {
		name    string
		targets []string
		want    []string
	}{
		{name: "claude", targets: []string{"claude"}, want: []string{"commits", "go-style"}},
		{name: "codex", targets: []string{"codex"}, want: []string{"commits", "project-router"}},
		{
			name:    "union without repeats",
			targets: []string{"claude", "codex"},
			want:    []string{"commits", "go-style", "project-router"},
		},
		{name: "no skills dir", targets: []string{"opencode"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := InstalledSkills(Dirs{Base: base}, testCase.targets)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("InstalledSkills = %v, want %v", got, testCase.want)
			}
		})
	}
}
