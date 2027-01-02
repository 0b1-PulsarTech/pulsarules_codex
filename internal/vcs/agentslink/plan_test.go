package agentslink

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type outcome struct {
	path  string
	state State
}

type planCase struct {
	name    string
	prepare func(t *testing.T, repo fixture)
	want    []outcome
}

func TestPlan(t *testing.T) {
	t.Parallel()

	testCases := []planCase{
		{name: "a new worktree gets the link", want: []outcome{{"tree/AGENTS.md", StateLink}}},
		{
			name: "our link is linked",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				symlink(
					t,
					filepath.Join(repo.main, "AGENTS.md"),
					filepath.Join(repo.tree, "AGENTS.md"),
				)
			},
			want: []outcome{{"tree/AGENTS.md", StateLinked}},
		},
		{
			name: "a relative link of the user's to the main file is linked",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				symlink(t, "../main/AGENTS.md", filepath.Join(repo.tree, "AGENTS.md"))
			},
			want: []outcome{{"tree/AGENTS.md", StateLinked}},
		},
		{
			name: "a real file is the owner's",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				write(t, filepath.Join(repo.tree, "AGENTS.md"), "my own\n")
			},
			want: []outcome{{"tree/AGENTS.md", StateOwnFile}},
		},
		{
			name: "a link elsewhere is the owner's",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				write(t, filepath.Join(repo.root, "shared.md"), "shared\n")
				symlink(t, "../shared.md", filepath.Join(repo.tree, "AGENTS.md"))
			},
			want: []outcome{{"tree/AGENTS.md", StateOwnFile}},
		},
		{
			name: "a broken link is replaced",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				symlink(t, "/nowhere/AGENTS.md", filepath.Join(repo.tree, "AGENTS.md"))
			},
			want: []outcome{{"tree/AGENTS.md", StateRelink}},
		},
		{
			name: "a missing worktree folder is skipped",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				if err := os.RemoveAll(repo.tree); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			want: []outcome{{"tree", StateSkipped}},
		},
		{
			name: "no main file, nothing to link",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				if err := os.Remove(filepath.Join(repo.main, "AGENTS.md")); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			want: []outcome{{"tree/AGENTS.md", StateSkipped}},
		},
		{
			name: "a file git does not exclude for us is not linked",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				write(t, filepath.Join(repo.main, ".git", "info", "exclude"), "")
			},
			want: []outcome{{"tree/AGENTS.md", StateSkipped}},
		},
		{
			name: "a file the branch tracks and the owner deleted stays deleted",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				tracked := filepath.Join(repo.tree, "AGENTS.md")
				write(t, tracked, "tracked\n")
				vcstest.Git(t, repo.tree, "add", "-f", "AGENTS.md")
				if err := os.Remove(tracked); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			want: []outcome{{"tree/AGENTS.md", StateOwnFile}},
		},
	}
	runPlanCases(t, testCases)
}

func TestPlan_Subfolder(t *testing.T) {
	t.Parallel()

	runPlanCases(t, []planCase{
		{
			name: "a subfolder project is linked in the folder the branch has",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				write(t, filepath.Join(repo.main, "web", "AGENTS.md"), "web\n")
				write(t, filepath.Join(repo.main, ".git", "info", "exclude"),
					"# pulsarules_cli\n/web/AGENTS.md\n/gone/AGENTS.md\n# end pulsarules_cli\n")
				write(t, filepath.Join(repo.main, "gone", "AGENTS.md"), "gone\n")
				write(t, filepath.Join(repo.tree, "web", "code.txt"), "code\n")
				if err := os.Remove(filepath.Join(repo.main, "AGENTS.md")); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			want: []outcome{
				{"tree/web/AGENTS.md", StateLink},
				{"tree/gone/AGENTS.md", StateSkipped},
			},
		},
		{
			name: "a folder that is a link is never written through",
			prepare: func(t *testing.T, repo fixture) {
				t.Helper()
				write(t, filepath.Join(repo.main, "web", "AGENTS.md"), "web\n")
				write(t, filepath.Join(repo.main, ".git", "info", "exclude"),
					"# pulsarules_cli\n/web/AGENTS.md\n# end pulsarules_cli\n")
				write(t, filepath.Join(repo.root, "elsewhere", "code.txt"), "code\n")
				symlink(t, filepath.Join(repo.root, "elsewhere"), filepath.Join(repo.tree, "web"))
				if err := os.Remove(filepath.Join(repo.main, "AGENTS.md")); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			want: []outcome{{"tree/web/AGENTS.md", StateSkipped}},
		},
	})
}

func TestPlan_Scope(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		from  string
		scope Scope
		want  []outcome
	}{
		{name: "here in the main checkout is nothing", from: "main", scope: ScopeHere},
		{
			name: "here is only this worktree", from: "tree", scope: ScopeHere,
			want: []outcome{{"tree/AGENTS.md", StateLink}},
		},
		{
			name: "all from a worktree covers every worktree", from: "tree", scope: ScopeAll,
			want: []outcome{{"tree/AGENTS.md", StateLink}, {"two/AGENTS.md", StateLink}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			vcstest.Git(t, repo.main, "worktree", "add", "-q", "-b", "two",
				filepath.Join(repo.root, "two"))
			links, err := Plan(t.Context(), filepath.Join(repo.root, testCase.from), testCase.scope)
			if err != nil {
				t.Fatalf("Plan: %v", err)
			}
			if got := outcomes(t, repo.root, links); !slices.Equal(got, testCase.want) {
				t.Fatalf("Plan = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestPlan_NoMainCheckout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		setup func(t *testing.T, repo fixture) (dir string)
		want  []outcome
	}{
		{
			name: "a bare repository and its worktree are skipped",
			setup: func(t *testing.T, repo fixture) string {
				t.Helper()
				bare := filepath.Join(repo.root, "bare.git")
				vcstest.Git(t, repo.main, "clone", "-q", "--bare", repo.main, bare)
				vcstest.Git(
					t,
					bare,
					"worktree",
					"add",
					"-q",
					"--detach",
					filepath.Join(repo.root, "of"),
				)
				return bare
			},
			want: []outcome{{"bare.git", StateSkipped}, {"of", StateSkipped}},
		},
		{
			name: "a worktree of a submodule is skipped",
			setup: func(t *testing.T, repo fixture) string {
				t.Helper()
				host := filepath.Join(repo.root, "host")
				vcstest.Git(t, repo.root, "init", "-q", host)
				vcstest.Git(t, host, "-c", "protocol.file.allow=always",
					"submodule", "add", "-q", repo.main, "sub")
				sub := filepath.Join(host, "sub")
				vcstest.Git(
					t,
					sub,
					"worktree",
					"add",
					"-q",
					"--detach",
					filepath.Join(repo.root, "of"),
				)
				return sub
			},
			want: []outcome{{"of", StateSkipped}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			links, err := Plan(t.Context(), testCase.setup(t, repo), ScopeAll)
			if err != nil {
				t.Fatalf("Plan: %v", err)
			}
			if got := outcomes(t, repo.root, links); !slices.Equal(got, testCase.want) {
				t.Fatalf("Plan = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestPlan_NoRepository(t *testing.T) {
	t.Parallel()

	if links, err := Plan(t.Context(), t.TempDir(), ScopeAll); err == nil {
		t.Fatalf("Plan = %+v, want an error", links)
	}
}

func runPlanCases(t *testing.T, testCases []planCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			if testCase.prepare != nil {
				testCase.prepare(t, repo)
			}
			links, err := Plan(t.Context(), repo.main, ScopeAll)
			if err != nil {
				t.Fatalf("Plan: %v", err)
			}
			if got := outcomes(t, repo.root, links); !slices.Equal(got, testCase.want) {
				t.Fatalf("Plan = %+v, want %+v (%+v)", got, testCase.want, links)
			}
		})
	}
}

func outcomes(t *testing.T, root string, links []Link) []outcome {
	t.Helper()
	got := make([]outcome, 0, len(links))
	for _, link := range links {
		rel, err := filepath.Rel(root, link.Path)
		if err != nil {
			t.Fatalf("rel: %v", err)
		}
		got = append(got, outcome{filepath.ToSlash(rel), link.State})
	}
	return got
}
