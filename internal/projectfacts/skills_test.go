package projectfacts

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSkills_IDsListsEveryDirOnce(t *testing.T) {
	t.Parallel()

	project, user := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(project, "alpha", "SKILL.md"), "# alpha\n")
	writeFile(t, filepath.Join(user, "alpha", "SKILL.md"), "# alpha\n")
	writeFile(t, filepath.Join(user, "beta", "SKILL.md"), "# beta\n")
	writeFile(t, filepath.Join(user, "bare", "notes.md"), "no skill file\n")

	got := New(
		Inputs{Root: project, SkillsDirs: []string{project, user, filepath.Join(user, "gone")}},
	).Skills().
		IDs()
	if want := []string{"alpha", "beta"}; !slices.Equal(got, want) {
		t.Errorf("IDs() = %v, want %v", got, want)
	}
}

func TestSkills_Installed(t *testing.T) {
	t.Parallel()

	project, user := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(project, "alpha", "SKILL.md"), "# alpha\n")
	writeFile(t, filepath.Join(user, "beta", "SKILL.md"), "# beta\n")
	writeFile(t, filepath.Join(user, "bare", "notes.md"), "no skill file\n")
	skills := New(Inputs{Root: project, SkillsDirs: []string{project, user}}).Skills()

	testCases := []struct {
		name string
		id   string
		want bool
	}{
		{name: "project dir", id: "alpha", want: true},
		{name: "user dir counts", id: "beta", want: true},
		{name: "directory without SKILL.md", id: "bare"},
		{name: "unknown", id: "gamma"},
		{name: "empty id", id: ""},
		{name: "path escape", id: "../alpha"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := skills.Installed(testCase.id); got != testCase.want {
				t.Errorf("Installed(%q) = %v, want %v", testCase.id, got, testCase.want)
			}
		})
	}
}
