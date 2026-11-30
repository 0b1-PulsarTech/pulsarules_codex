package hook

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewDispatcher_FallbackUsesTheSharedInputs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	installSkillFixture(t, filepath.Join(root, ".claude", "skills"), "go-style")
	override := t.TempDir()
	installSkillFixture(t, override, "dart-style")
	testCases := []struct {
		name      string
		skillsDir string
		id        string
		want      bool
	}{
		{"the project layout counts without an override", "", "go-style", true},
		{"an override replaces the project layout", override, "go-style", false},
		{"an override lists its own skills", override, "dart-style", true},
		{
			"empty entries of the list are dropped",
			string(os.PathListSeparator) + override, "dart-style", true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			disp := NewDispatcher(Deps{ProjectDir: root, SkillsDir: testCase.skillsDir})
			if got := disp.facts.SkillInstalled(testCase.id); got != testCase.want {
				t.Errorf("SkillInstalled(%q) = %v, want %v", testCase.id, got, testCase.want)
			}
		})
	}
}
