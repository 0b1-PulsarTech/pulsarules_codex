package agentslink

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestApply_LeavesTheWorktreeClean(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		prepare func(t *testing.T, repo fixture)
	}{
		{name: "a new link"},
		{
			name: "a broken link replaced",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				symlink(t, "/nowhere/AGENTS.md", filepath.Join(repo.tree, "AGENTS.md"))
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			if testCase.prepare != nil {
				testCase.prepare(t, repo)
			}
			for _, want := range []int{1, 0} {
				applied := planAndApply(t, repo)
				if applied != want {
					t.Fatalf("applied = %d, want %d", applied, want)
				}
			}
			disktest.AssertContent(t, filepath.Join(repo.tree, "AGENTS.md"), "the owner's text\n")
			if status := vcstest.Git(t, repo.tree, "status", "--porcelain"); status != "" {
				t.Fatalf("status = %q, want clean", status)
			}
			vcstest.Git(t, repo.main, "worktree", "remove", repo.tree)
			disktest.AssertContent(t, filepath.Join(repo.main, "AGENTS.md"), "the owner's text\n")
		})
	}
}

func TestApply(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		state   State
		prepare func(t *testing.T, path string)
		want    int
		wantErr bool
		content string
	}{
		{
			name: "a file written since the plan survives a link step", state: StateLink,
			prepare: func(t *testing.T, path string) { t.Helper(); write(t, path, "mine\n") },
			wantErr: true, content: "mine\n",
		},
		{
			name: "a file written since the plan survives a relink step", state: StateRelink,
			prepare: func(t *testing.T, path string) { t.Helper(); write(t, path, "mine\n") },
			content: "mine\n",
		},
		{
			name: "a link another run made is no failure", state: StateLink,
			prepare: func(t *testing.T, path string) {
				t.Helper()
				symlink(t, filepath.Join(filepath.Dir(path), "source"), path)
			},
			content: "source\n",
		},
		{name: "an own file step writes nothing", state: StateOwnFile},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			source, path := filepath.Join(dir, "source"), filepath.Join(dir, "AGENTS.md")
			write(t, source, "source\n")
			if testCase.prepare != nil {
				testCase.prepare(t, path)
			}
			applied, err := Apply([]Link{{Path: path, Target: source, State: testCase.state}})
			if applied != testCase.want || (err != nil) != testCase.wantErr {
				t.Fatalf("Apply = %d, %v, want %d, error %v",
					applied, err, testCase.want, testCase.wantErr)
			}
			if testCase.content != "" {
				disktest.AssertContent(t, path, testCase.content)
				return
			}
			if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
				t.Fatalf("stat = %v, want no file", statErr)
			}
		})
	}
}

func planAndApply(t *testing.T, repo fixture) (applied int) {
	t.Helper()
	links, err := Plan(t.Context(), repo.main, ScopeAll)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if applied, err = Apply(links); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return applied
}

func TestDropLink(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		prepare func(t *testing.T, path string)
		want    bool
		left    []string
	}{
		{
			name:    "a broken link goes",
			prepare: func(t *testing.T, path string) { t.Helper(); symlink(t, "gone", path) },
			want:    true,
		},
		{
			name:    "a file written since the check stays",
			prepare: func(t *testing.T, path string) { t.Helper(); write(t, path, "mine\n") },
			left:    []string{"AGENTS.md"},
		},
		{
			name: "a relative link that leads somewhere again stays",
			prepare: func(t *testing.T, path string) {
				t.Helper()
				write(t, filepath.Join(filepath.Dir(path), "source"), "source\n")
				symlink(t, "source", path)
			},
			left: []string{"AGENTS.md", "source"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			path := filepath.Join(dir, "AGENTS.md")
			testCase.prepare(t, path)
			got, err := dropLink(path)
			if err != nil || got != testCase.want {
				t.Fatalf("dropLink = %v, %v, want %v", got, err, testCase.want)
			}
			if names := entries(t, dir); !slices.Equal(names, testCase.left) {
				t.Fatalf("left = %v, want %v", names, testCase.left)
			}
		})
	}
}

func entries(t *testing.T, dir string) (names []string) {
	t.Helper()
	found, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range found {
		names = append(names, entry.Name())
	}
	return names
}

func TestGiveBack(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		written string
		wantErr bool
		content string
		left    []string
	}{
		{name: "the name is free", content: "moved\n", left: []string{"AGENTS.md"}},
		{
			name: "a newer file keeps the name", written: "newer\n", wantErr: true,
			content: "newer\n", left: []string{"AGENTS.md", "aside"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			aside, path := filepath.Join(dir, "aside"), filepath.Join(dir, "AGENTS.md")
			write(t, aside, "moved\n")
			if testCase.written != "" {
				write(t, path, testCase.written)
			}
			if err := giveBack(aside, path); (err != nil) != testCase.wantErr {
				t.Fatalf("giveBack = %v, want error %v", err, testCase.wantErr)
			}
			disktest.AssertContent(t, path, testCase.content)
			if names := entries(t, dir); !slices.Equal(names, testCase.left) {
				t.Fatalf("left = %v, want %v", names, testCase.left)
			}
		})
	}
}
