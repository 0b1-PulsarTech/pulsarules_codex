package agentslink

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestJudgeLink(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		target string
		state  State
		detail string
	}{
		{name: "the wanted file", target: "wanted", state: StateLinked},
		{name: "another file", target: "other", state: StateOwnFile, detail: "a link of your own"},
		{name: "nothing there", target: "gone", state: StateRelink, detail: "broken link to gone"},
		{name: "a loop", target: "link", state: StateOwnFile, detail: "a link of your own"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			write(t, filepath.Join(dir, "wanted"), "wanted\n")
			write(t, filepath.Join(dir, "other"), "other\n")
			path := filepath.Join(dir, "link")
			symlink(t, testCase.target, path)
			wanted, err := os.Stat(filepath.Join(dir, "wanted"))
			if err != nil {
				t.Fatalf("stat: %v", err)
			}
			state, detail := judgeLink(path, wanted)
			if state != testCase.state || detail != testCase.detail {
				t.Fatalf("judgeLink = %s %q, want %s %q",
					state, detail, testCase.state, testCase.detail)
			}
		})
	}
}

func TestPlan_KeepsTheOwnersLink(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, script string
		scope        Scope
		want         State
	}{
		{"broken, seen by the trigger", "ln -s /gone/AGENTS.md .", ScopeHere, StateOwnFile},
		{
			"broken and tracked", "ln -s gone/AGENTS.md . && git add -f AGENTS.md",
			ScopeAll, StateOwnFile,
		},
		{"no longer ignored", "echo '!AGENTS.md' >.gitignore", ScopeAll, StateSkipped},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			vcstest.Git(t, repo.tree, "-c", "alias.sh=!"+testCase.script, "sh")
			links, err := Plan(t.Context(), repo.tree, testCase.scope)
			want := []outcome{{"tree/AGENTS.md", testCase.want}}
			if got := outcomes(t, repo.root, links); err != nil || !slices.Equal(got, want) {
				t.Fatalf("Plan = %+v, %v, want %+v", links, err, want)
			}
		})
	}
}

func TestPlan_SaysTheOwnersFileDiffers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, content, want string
	}{
		{"an edited copy", "edited\n", "differs from the main file"},
		{"an equal copy", "the owner's text\n", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			write(t, filepath.Join(repo.tree, "AGENTS.md"), testCase.content)
			links, err := Plan(t.Context(), repo.tree, ScopeAll)
			if err != nil || len(links) != 1 || links[0].Detail != testCase.want {
				t.Fatalf("Plan = %+v, %v, want detail %q", links, err, testCase.want)
			}
		})
	}
}
