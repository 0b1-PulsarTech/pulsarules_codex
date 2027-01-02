package githook

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

const ownSection = "hook.pulsarules-agents-file."

func configHookRepo(t *testing.T) (main, calls string) {
	t.Helper()
	root := t.TempDir()
	main, calls = filepath.Join(root, "main"), filepath.Join(root, "calls")
	if err := os.Mkdir(main, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(t, main)
	vcstest.Git(t, main, "config", "hook.probe.event", "post-checkout")
	vcstest.Git(t, main, "config", "hook.probe.command", ":")
	if listed, err := vcstest.Try(t, main, "hook", "list", "post-checkout"); err != nil {
		t.Skipf("this git runs no hook from config: %s", listed)
	}
	vcstest.Git(t, main, "config", "--remove-section", "hook.probe")
	vcstest.Git(t, main, "commit", "-q", "--allow-empty", "-m", "base")
	writeScript(t, filepath.Join(main, "AGENTS.md"), "text\n")
	writeScript(t, filepath.Join(main, ".git", "hooks", selfbin.Name), "#!/bin/sh\n"+
		"echo \"$*\" >>'"+calls+"'\necho noise\nln -s '"+
		filepath.Join(main, "AGENTS.md")+"' AGENTS.md\n")
	return main, calls
}

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestConfigHook_LinksANewWorktree(t *testing.T) {
	t.Parallel()

	const called = "link-agents --project . --here --apply\n"
	add := func(t *testing.T, main, tree string) {
		t.Helper()
		vcstest.Git(t, main, "worktree", "add", "-q", "-b", "feat", tree)
	}
	testCases := []struct {
		name    string
		prepare func(t *testing.T, main string)
		make    func(t *testing.T, main, tree string)
	}{
		{name: "worktree add", make: add},
		{
			name: "with core.hooksPath",
			prepare: func(t *testing.T, main string) {
				t.Helper()
				vcstest.Git(t, main, "config", "core.hooksPath", t.TempDir())
			},
			make: add,
		},
		{
			name: "a checkout without files, then the hook run by name",
			make: func(t *testing.T, main, tree string) {
				t.Helper()
				vcstest.Git(t, main, "worktree", "add", "-q", "--no-checkout", "-b", "feat", tree)
				vcstest.Git(t, tree, "reset", "-q", "--hard")
				head := vcstest.Git(t, main, "rev-parse", "HEAD")
				vcstest.Git(t, tree, "hook", "run", "--ignore-missing", "post-checkout", "--",
					"0000000000000000000000000000000000000000", head, "1")
			},
		},
		{
			name: "a prepared checkout, then a new branch",
			make: func(t *testing.T, main, tree string) {
				t.Helper()
				vcstest.Git(t, main, "worktree", "add", "-q", "--detach", "--no-checkout", tree)
				vcstest.Git(t, tree, "reset", "-q", "--hard")
				vcstest.Git(t, tree, "checkout", "-q", "--no-track", "-b", "feat", "HEAD")
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			main, calls := configHookRepo(t)
			if testCase.prepare != nil {
				testCase.prepare(t, main)
			}
			isActive, err := InstallConfigHook(main)
			if err != nil || !isActive {
				t.Fatalf("InstallConfigHook = %v, %v, want active", isActive, err)
			}
			tree := filepath.Join(filepath.Dir(main), "tree")
			testCase.make(t, main, tree)
			disktest.AssertContent(t, filepath.Join(tree, "AGENTS.md"), "text\n")
			disktest.AssertContent(t, calls, called)
			vcstest.Git(t, tree, "checkout", "-q", "-b", "again")
			disktest.AssertContent(t, calls, called)
		})
	}
}

func TestConfigHook_NeverFailsOrPrints(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		binary string
	}{
		{name: "no binary"},
		{name: "a failing binary", binary: "#!/bin/sh\nexit 3\n"},
		{name: "a printing binary", binary: "#!/bin/sh\necho noise\n"},
		{name: "a binary that complains", binary: "#!/bin/sh\necho unknown >&2; exit 2\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			main, _ := configHookRepo(t)
			binary := filepath.Join(main, ".git", "hooks", selfbin.Name)
			if err := os.Remove(binary); err != nil {
				t.Fatalf("remove: %v", err)
			}
			if testCase.binary != "" {
				writeScript(t, binary, testCase.binary)
			}
			if _, err := InstallConfigHook(main); err != nil {
				t.Fatalf("InstallConfigHook: %v", err)
			}
			tree := filepath.Join(filepath.Dir(main), "tree")
			add := "alias.sh=!git worktree add -q -b feat '" + tree + "' 2>&1"
			if out := vcstest.Git(t, main, "-c", add, "sh"); out != "" {
				t.Fatalf("worktree add printed %q", out)
			}
		})
	}
}

func TestInstallConfigHook_KeepsTheProjectsHooks(t *testing.T) {
	t.Parallel()

	main, calls := configHookRepo(t)
	ran := filepath.Join(filepath.Dir(main), "ran")
	writeScript(t, filepath.Join(main, ".git", "hooks", "post-checkout"),
		"#!/bin/sh\necho file >>'"+ran+"'\n")
	vcstest.Git(t, main, "config", "hook.mine.event", "post-checkout")
	vcstest.Git(t, main, "config", "hook.mine.command", "echo config >>'"+ran+"'; :")
	const ownersKeys = `^hook\.mine\.`
	before := vcstest.Git(t, main, "config", "--local", "--get-regexp", ownersKeys)

	for range 2 {
		if _, err := InstallConfigHook(main); err != nil {
			t.Fatalf("InstallConfigHook: %v", err)
		}
	}
	keys := vcstest.Git(t, main,
		"config", "--local", "--name-only", "--get-regexp", `^hook\.pulsarules`)
	if want := ownSection + "event\n" + ownSection + "command"; keys != want {
		t.Fatalf("keys = %q, want %q", keys, want)
	}
	vcstest.Git(
		t,
		main,
		"worktree",
		"add",
		"-q",
		"-b",
		"feat",
		filepath.Join(filepath.Dir(main), "t"),
	)
	disktest.AssertContent(t, ran, "config\nfile\n")
	disktest.AssertContent(t, calls, "link-agents --project . --here --apply\n")

	if err := RemoveConfigHook(main); err != nil {
		t.Fatalf("RemoveConfigHook: %v", err)
	}
	if left, err := vcstest.Try(t, main,
		"config", "--local", "--get-regexp", `^hook\.pulsarules`); err == nil {
		t.Fatalf("left %q", left)
	}
	if after := vcstest.Git(
		t,
		main,
		"config",
		"--local",
		"--get-regexp",
		ownersKeys,
	); after != before {
		t.Fatalf("owner's hook = %q, want %q", after, before)
	}
	if err := RemoveConfigHook(main); err != nil {
		t.Fatalf("second RemoveConfigHook: %v", err)
	}
}

func TestInstallConfigHook_LeavesItDisabled(t *testing.T) {
	t.Parallel()

	main, _ := configHookRepo(t)
	vcstest.Git(t, main, "config", ownSection+"enabled", "false")

	isActive, err := InstallConfigHook(main)
	if err != nil || !isActive {
		t.Fatalf("InstallConfigHook = %v, %v, want a git that knows it", isActive, err)
	}
	if got := vcstest.Git(t, main, "config", ownSection+"enabled"); got != "false" {
		t.Fatalf("enabled = %q, want false", got)
	}
}

func TestConfigHook_NoRepository(t *testing.T) {
	t.Parallel()

	_, installErr := InstallConfigHook(t.TempDir())
	for _, err := range []error{installErr, RemoveConfigHook(t.TempDir())} {
		if !errors.Is(err, vcs.ErrNoRepository) {
			t.Fatalf("err = %v, want %v", err, vcs.ErrNoRepository)
		}
	}
}

func TestConfigHook_StartsTheBinaryOnlyInAWorktree(t *testing.T) {
	t.Parallel()

	main, calls := configHookRepo(t)
	if err := os.Remove(filepath.Join(main, "AGENTS.md")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := InstallConfigHook(main); err != nil {
		t.Fatalf("InstallConfigHook: %v", err)
	}
	vcstest.Git(t, main, "checkout", "-q", "-b", "other")
	if _, err := os.Stat(calls); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat = %v, want the binary not started in the main checkout", err)
	}
	tree := filepath.Join(filepath.Dir(main), "tree")
	vcstest.Git(t, main, "worktree", "add", "-q", "-b", "feat", tree)
	disktest.AssertContent(t, calls, "link-agents --project . --here --apply\n")
}
