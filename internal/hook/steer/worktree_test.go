package steer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type realEnv struct {
	fakeEnv
	facts Facts
}

func (env realEnv) Resolve(cwd, target string) (string, bool) {
	return env.facts.Resolve(cwd, target)
}

func (env realEnv) Worktree(cwd, target string) (Linked, bool) {
	return env.facts.Worktree(cwd, target)
}

type repoLayout struct{ main, outside, nested, link, sub, vendored string }

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func linkWorktree(t *testing.T, main, name, dir string) {
	t.Helper()
	admin := filepath.Join(main, ".git", "worktrees", name)
	write(t, filepath.Join(admin, "gitdir"), filepath.Join(dir, ".git")+"\n")
	write(t, filepath.Join(admin, "commondir"), "../..\n")
	write(t, filepath.Join(admin, "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(dir, ".git"), "gitdir: "+admin+"\n")
	write(t, filepath.Join(dir, "pkg", "file.go"), "package pkg\n")
}

func newRepo(t *testing.T) repoLayout {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := repoLayout{
		main:     filepath.Join(base, "main"),
		outside:  filepath.Join(base, "else where", "wt"),
		nested:   filepath.Join(base, "main", ".claude", "worktrees", "wt1"),
		link:     filepath.Join(base, "main", "link"),
		sub:      filepath.Join(base, "else where", "wt", "sub"),
		vendored: filepath.Join(base, "else where", "wt", "vendor", "dep"),
	}
	write(t, filepath.Join(repo.main, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(repo.main, "pkg", "file.go"), "package pkg\n")
	linkWorktree(t, repo.main, "wt", repo.outside)
	linkWorktree(t, repo.main, "wt1", repo.nested)
	admin := filepath.Join(repo.main, ".git", "worktrees", "wt", "modules", "sub")
	write(t, filepath.Join(repo.sub, ".git"), "gitdir: "+admin+"\n")
	write(t, filepath.Join(repo.sub, "pkg", "file.go"), "package pkg\n")
	write(t, filepath.Join(repo.vendored, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(repo.vendored, "pkg", "file.go"), "package pkg\n")
	if err = os.Symlink(repo.outside, repo.link); err != nil {
		t.Fatal(err)
	}
	return repo
}

func realSteerer(t *testing.T, root string, onPath bool) *Steerer {
	t.Helper()
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatal(err)
	}
	res := projectfacts.New(projectfacts.Inputs{Root: root})
	env := realEnv{
		languages: map[language.ID]bool{language.Go: true},
		servers:   map[string]string{"gopls": "gopls"},
		cfg:       hookcfg.PreSearch{Mode: hookcfg.ModeDeny},
		facts:     Facts{Root: root, Resolver: func() *projectfacts.Resolver { return res }},
	}
	return New(Deps{
		Env: env, Templates: templates.New(assets),
		Which: func(string) bool { return onPath },
	})
}

func grepIn(path, cwd string) searchintent.Request {
	return searchintent.Request{
		Tool: "Grep", Pattern: "HandlerSet", Type: "go", Path: path, CWD: cwd,
	}
}

func shellIn(command, cwd string) searchintent.Request {
	return searchintent.Request{Tool: "Bash", Command: command, CWD: cwd}
}

func TestDecide_RealLinkedWorktreeLayouts(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	search := " && grep -rn HandlerSet --include=*.go ."
	testCases := []struct {
		name string
		req  searchintent.Request
		want string
	}{
		{
			"a Grep path in a worktree outside the project",
			grepIn(repo.outside+"/pkg", repo.main),
			repo.outside,
		},
		{
			"cd into a quoted worktree outside the project",
			shellIn("cd '"+repo.outside+"'"+search, repo.main),
			repo.outside,
		},
		{"cd in a subshell", shellIn("(cd '"+repo.outside+"'"+search+")", repo.main), repo.outside},
		{
			"a worktree under the skipped .claude dir",
			grepIn(repo.nested+"/pkg", repo.main),
			repo.nested,
		},
		{
			"a symlink to a worktree outside the project",
			grepIn(repo.link+"/pkg", repo.main),
			repo.outside,
		},
		{"a submodule inside a worktree", grepIn(repo.sub+"/pkg", repo.main), ""},
		{"a nested repository inside a worktree", grepIn(repo.vendored+"/pkg", repo.main), ""},
		{"the main checkout", grepIn(repo.main+"/pkg", repo.main), ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dec, _ := realSteerer(t, repo.main, true).Decide(testCase.req, "")
			if dec.Worktree != testCase.want {
				t.Errorf("Worktree = %q, want %q", dec.Worktree, testCase.want)
			}
			if testCase.want != "" && !dec.Deny {
				t.Errorf("Decision %+v does not deny", dec)
			}
		})
	}
}

func TestDecide_SessionRootedInTheWorktreeKeepsTheMCP(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	steerer := realSteerer(t, repo.outside, true)
	dec, ok := steerer.Decide(grepIn(repo.outside+"/pkg", repo.outside), "")
	if !ok || dec.Worktree != "" {
		t.Fatalf("Decide = %+v, %v; want the MCP, no worktree", dec, ok)
	}
	text, err := steerer.Deny(dec, 1)
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, text, []string{"mcp__gopls__go_search"}, []string{"gopls workspace_symbol"})
}

func TestDeny_WorktreeTextQuotesTheDirectory(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	steerer := realSteerer(t, repo.main, true)
	dec, _ := steerer.Decide(grepIn(repo.outside+"/pkg", repo.main), "")
	text, err := steerer.Deny(dec, 1)
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, text, []string{"cd '" + repo.outside + "' && gopls workspace_symbol"}, nil)
}

func TestNudge_WorktreeWithoutGoplsWarnsAboutBlindMCP(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	steerer := realSteerer(t, repo.main, false)
	dec, _ := steerer.Decide(grepIn(repo.outside+"/pkg", repo.main), "")
	text, err := steerer.Nudge(dec)
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, text, []string{"cannot see", "bounded grep", "go_search"}, nil)
}
