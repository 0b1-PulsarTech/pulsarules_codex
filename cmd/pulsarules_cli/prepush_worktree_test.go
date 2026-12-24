package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type pushSpelling struct {
	from      string
	args, env []string
}

func newSeparatePush(t *testing.T, source string) separateRepo {
	t.Helper()
	repo := newHookRepo(t, "pre-push")
	addRemote(t, repo.dir, "origin")
	vcstest.Git(t, repo.dir, "push", "-q", "--no-verify", "origin", "main")
	commitOn(t, repo.dir, "feat/push", "acme.go", source)
	separate := moveGitDir(t, repo)
	separate.outside = filepath.Join(separate.outside, "deeper-than-its-siblings")
	for _, dir := range []string{separate.outside, filepath.Join(repo.dir, "sub")} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatalf("make a directory to push from: %v", err)
		}
	}
	return separate
}

func relate(t *testing.T, from, target string) string {
	t.Helper()
	rel, err := filepath.Rel(from, target)
	if err != nil {
		t.Fatalf("relate %s to %s: %v", target, from, err)
	}
	return rel
}

func typed(from, store, workTree string) pushSpelling {
	return pushSpelling{
		from: from, args: []string{"--git-dir=" + store, "--work-tree=" + workTree},
	}
}

func fromSubdirectory(t *testing.T, repo separateRepo) pushSpelling {
	t.Helper()
	sub := filepath.Join(repo.dir, "sub")
	return typed(sub, relate(t, sub, repo.store), "..")
}

func TestMain_PrePushOfASeparateGitDirReadsThePathsAsTyped(t *testing.T) {
	t.Parallel()

	const refusal = "cannot open the work tree"
	testCases := []struct {
		name      string
		source    string
		spell     func(t *testing.T, repo separateRepo) pushSpelling
		wantBlock string
	}{
		{
			name: "absolute paths", source: violationSource, wantBlock: "forbidden-import",
			spell: func(_ *testing.T, repo separateRepo) pushSpelling {
				return typed(repo.outside, repo.store, repo.dir)
			},
		},
		{
			name: "relative paths from outside", source: violationSource,
			wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				return typed(repo.outside,
					relate(t, repo.outside, repo.store), relate(t, repo.outside, repo.dir))
			},
		},
		{
			name: "relative git dir with an absolute work tree", source: violationSource,
			wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				return typed(repo.outside, relate(t, repo.outside, repo.store), repo.dir)
			},
		},
		{
			name:   "git dir inside the work tree, relative paths from outside",
			source: violationSource, wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				own := filepath.Join(repo.dir, ".git")
				if err := os.Rename(repo.store, own); err != nil {
					t.Fatalf("move the git dir back: %v", err)
				}
				return typed(repo.outside,
					relate(t, repo.outside, own), relate(t, repo.outside, repo.dir))
			},
		},
		{
			name: "exported relative work tree", source: violationSource,
			wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				return pushSpelling{from: repo.outside, env: []string{
					"GIT_DIR=" + repo.store,
					"GIT_WORK_TREE=" + relate(t, repo.outside, repo.dir),
				}}
			},
		},
		{
			name: "pushed branch that is not checked out", source: violationSource,
			wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				repo.git(t, "switch", "-q", "main")
				return fromSubdirectory(t, repo)
			},
		},
		{
			name: "parent work tree from a subdirectory", source: violationSource,
			wantBlock: "forbidden-import", spell: fromSubdirectory,
		},
		{
			name: "clean push from a subdirectory", source: changedSource,
			spell: fromSubdirectory,
		},
		{
			name: "work tree inside another repository", source: violationSource,
			wantBlock: "forbidden-import",
			spell: func(t *testing.T, repo separateRepo) pushSpelling {
				t.Helper()
				vcstest.Init(t, filepath.Dir(repo.dir))
				return fromSubdirectory(t, repo)
			},
		},
		{
			name: "work tree spelled with a trailing slash", source: changedSource,
			spell: func(_ *testing.T, repo separateRepo) pushSpelling {
				return typed(repo.dir, repo.store, "./")
			},
		},
		{
			name: "work tree that does not exist", source: changedSource, wantBlock: refusal,
			spell: func(_ *testing.T, repo separateRepo) pushSpelling {
				return typed(repo.dir, repo.store, "missing")
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newSeparatePush(t, testCase.source)
			spelling := testCase.spell(t, repo)
			args := slices.Concat(spelling.args, []string{"push", "-q", "origin", "feat/push"})
			out, err := vcstest.TryWithEnv(t, spelling.from,
				slices.Concat(repo.env, spelling.env), args...)
			assertBlock(t, out, err, testCase.wantBlock)
		})
	}
}
