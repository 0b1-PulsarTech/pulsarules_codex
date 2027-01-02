package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func checkouts(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	main, linked := filepath.Join(root, "crab"), filepath.Join(root, "feature_x")
	if err = os.Mkdir(main, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(t, main)
	vcstest.Git(t, main, "commit", "--quiet", "--allow-empty", "-m", "x")
	vcstest.Git(t, main, "worktree", "add", "--quiet", linked)
	for _, dir := range []string{main, linked} {
		if err = os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	return root
}

func TestLinkedToMain(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		dir       string
		target    string
		isWritten bool
		want      string
	}{
		{
			name:      "a worktree linked to main",
			dir:       "feature_x",
			target:    "crab/AGENTS.md",
			isWritten: true,
			want:      "crab/AGENTS.md",
		},
		{
			name:      "a relative link",
			dir:       "feature_x",
			target:    "../crab/AGENTS.md",
			isWritten: true,
			want:      "crab/AGENTS.md",
		},
		{
			name:   "a link to a main file not written yet",
			dir:    "feature_x",
			target: "crab/AGENTS.md",
			want:   "crab/AGENTS.md",
		},
		{
			name:   "a project in a subdirectory",
			dir:    "feature_x/sub",
			target: "crab/sub/AGENTS.md",
			want:   "crab/sub/AGENTS.md",
		},
		{name: "a link elsewhere", dir: "feature_x", target: "dotfiles.md", isWritten: true},
		{
			name:      "a link to another directory of main",
			dir:       "feature_x",
			target:    "crab/sub/AGENTS.md",
			isWritten: true,
		},
		{name: "a real file", dir: "feature_x"},
		{name: "the main checkout itself", dir: "crab", target: "dotfiles.md"},
		{name: "outside a repository", dir: ".", target: "dotfiles.md"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := checkouts(t)
			dir := filepath.Join(root, testCase.dir)
			path := filepath.Join(dir, FileName)
			target := testCase.target
			if target != "" && !filepath.IsAbs(target) && target[0] != '.' {
				target = filepath.Join(root, target)
			}
			if testCase.isWritten {
				overwrite(t, absolute(dir, target), "x\n")
			}
			if target == "" {
				overwrite(t, path, "x\n")
			} else if err := os.Symlink(target, path); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			want := ""
			if testCase.want != "" {
				want = filepath.Join(root, testCase.want)
			}
			got, isLinked, err := linkedToMain(dir)
			if err != nil || got != want || isLinked != (want != "") {
				t.Errorf("linkedToMain = %q, %t, want %q", got, isLinked, want)
			}
		})
	}
}

func absolute(dir, target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(dir, target)
}

func TestProjectName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		dir  string
		want string
	}{
		{name: "the main checkout", dir: "crab", want: "crab"},
		{name: "a worktree takes the main name", dir: "feature_x", want: "crab"},
		{name: "a subdirectory keeps its own", dir: "feature_x/sub", want: "sub"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := checkouts(t)
			if got := projectName(filepath.Join(root, testCase.dir)); got != testCase.want {
				t.Errorf("projectName = %q, want %q", got, testCase.want)
			}
		})
	}
	t.Run("a worktree of a bare repository keeps its own", func(t *testing.T) {
		t.Parallel()

		root := checkouts(t)
		bare, tree := filepath.Join(root, "store.git"), filepath.Join(root, "feature_y")
		vcstest.Git(t, root, "clone", "--quiet", "--bare", "crab", bare)
		vcstest.Git(t, bare, "worktree", "add", "--quiet", "--detach", tree)
		if got := projectName(tree); got != "feature_y" {
			t.Errorf("projectName = %q, want feature_y", got)
		}
	})
	t.Run("the title of a worktree names the main checkout", func(t *testing.T) {
		t.Parallel()

		req := request(t, filepath.Join(checkouts(t), "feature_x"))
		if _, _, err := Write(req); err != nil {
			t.Fatalf("Write: %v", err)
		}
		got := fileOf(t, filepath.Join(req.Dir, FileName))
		if !strings.HasPrefix(got, "# AGENTS.md - crab\n") {
			t.Errorf("title = %q, want crab", strings.SplitN(got, "\n", 2)[0])
		}
	})
	t.Run("outside a repository", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "plain")
		if got := projectName(dir); got != "plain" {
			t.Errorf("projectName = %q, want plain", got)
		}
	})
}

func TestLinkedToMain_GitDirectoryElsewhere(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		init []string
	}{
		{name: "a submodule layout", init: []string{"init", "--quiet", "--separate-git-dir"}},
		{
			name: "a bare repository beside its worktrees",
			init: []string{"init", "--quiet", "--bare"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			seed, gitDir := filepath.Join(root, "seed"), filepath.Join(root, "store")
			if err = os.Mkdir(seed, 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			vcstest.Git(t, seed, append(testCase.init, gitDir)...)
			first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
			vcstest.Git(t, gitDir, "worktree", "add", "--quiet", "--orphan", "-b", "one", first)
			vcstest.Git(t, gitDir, "worktree", "add", "--quiet", "--orphan", "-b", "two", second)
			want := filepath.Join(first, FileName)
			if err = os.Symlink(want, filepath.Join(second, FileName)); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			if got, isLinked, linkErr := linkedToMain(
				second,
			); linkErr != nil || got != want ||
				!isLinked {
				t.Errorf("linkedToMain = %q, %v, want %q", got, isLinked, want)
			}
		})
	}
}

func TestLinkedToMain_MainFileIsItselfALink(t *testing.T) {
	t.Parallel()

	root := checkouts(t)
	want := filepath.Join(root, "crab", FileName)
	if err := os.Symlink("CLAUDE.md", want); err != nil {
		t.Fatalf("symlink main: %v", err)
	}
	if err := os.Symlink(want, filepath.Join(root, "feature_x", FileName)); err != nil {
		t.Fatalf("symlink worktree: %v", err)
	}
	got, isLinked, err := linkedToMain(filepath.Join(root, "feature_x"))
	if err != nil || got != want || !isLinked {
		t.Errorf("linkedToMain = %q, %v, want %q", got, isLinked, want)
	}
}

func TestInstall_GitDoesNotAnswer(t *testing.T) {
	testCases := []struct {
		name     string
		isLink   bool
		wantWarn string
	}{
		{name: "a link is left alone", isLink: true, wantWarn: "git executable not found"},
		{name: "a plain file is written"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := checkouts(t)
			main := filepath.Join(root, "crab", FileName)
			dir := filepath.Join(root, "feature_x")
			overwrite(t, main, "<!-- "+ownedfile.Marker+" -->\n")
			if testCase.isLink {
				if err := os.Symlink(main, filepath.Join(dir, FileName)); err != nil {
					t.Fatalf("symlink: %v", err)
				}
			}
			req := request(t, dir)
			t.Setenv("PATH", "")

			var rpt report.Report
			if err := Install(req, &rpt); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if got := fileOf(t, main); got != "<!-- "+ownedfile.Marker+" -->\n" {
				t.Errorf("main file changed: %q", got)
			}
			if testCase.isLink && !holds(rpt.Warnings, testCase.wantWarn) {
				t.Errorf("warnings = %q, want %q", rpt.Warnings, testCase.wantWarn)
			}
			if isWritten := holds(rpt.Notes, "wrote "); isWritten == testCase.isLink {
				t.Errorf("notes = %q, wrote = %t", rpt.Notes, isWritten)
			}
			rpt = report.Report{}
			if err := Remove(dir, &rpt); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if testCase.isLink && !holds(rpt.Warnings, testCase.wantWarn) {
				t.Errorf("uninstall warnings = %q, want %q", rpt.Warnings, testCase.wantWarn)
			}
			if got := fileOf(t, main); got != "<!-- "+ownedfile.Marker+" -->\n" {
				t.Errorf("main file changed by uninstall: %q", got)
			}
		})
	}
}

func TestInstall_GitRefusesTheTargetFolder(t *testing.T) {
	t.Parallel()

	root := checkouts(t)
	broken, dir := filepath.Join(root, "broken"), filepath.Join(root, "feature_x")
	if err := os.Mkdir(broken, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	overwrite(t, filepath.Join(broken, ".git"), "gitdir: "+filepath.Join(root, "nowhere")+"\n")
	target, page := filepath.Join(broken, FileName), "<!-- "+ownedfile.Marker+" -->\n"
	overwrite(t, target, page)
	if err := os.Symlink(target, filepath.Join(dir, FileName)); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	var rpt report.Report
	if err := Install(request(t, dir), &rpt); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if got := fileOf(t, target); got != page {
		t.Errorf("target changed: %q", got)
	}
	if !holds(rpt.Warnings, "tell where the AGENTS.md link leads") {
		t.Errorf("warnings = %q, want the reason", rpt.Warnings)
	}
}
