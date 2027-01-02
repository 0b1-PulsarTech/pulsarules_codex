package install

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type unseenCase struct {
	name   string
	files  []string
	link   string
	lay    func(tb testing.TB, dir string)
	isGone bool
}

func commitAll(tb testing.TB, dir string) {
	tb.Helper()

	vcstest.Git(tb, dir, "add", "-A")
	vcstest.Git(tb, dir, "commit", "-qm", "x")
}

func nestedRepo(tb testing.TB, dir string) {
	tb.Helper()

	vcstest.Init(tb, dir)
	nested := filepath.Join(dir, "svc")
	writeFiles(tb, nested, []string{"go.mod", "x.go"})
	vcstest.Init(tb, nested)
	commitAll(tb, nested)
}

func lockedModule(tb testing.TB, dir string) {
	tb.Helper()

	vcstest.Init(tb, dir)
	writeFiles(tb, dir, []string{"svc/go.mod"})
	module := filepath.Join(dir, "svc")
	if err := os.Chmod(module, 0); err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = os.Chmod(module, 0o700) })
}

func sparseCheckout(tb testing.TB, dir string) {
	tb.Helper()

	vcstest.Init(tb, dir)
	commitAll(tb, dir)
	if err := os.RemoveAll(filepath.Join(dir, "svc")); err != nil {
		tb.Fatal(err)
	}
}

func unseenCases() []unseenCase {
	return []unseenCase{
		{name: "git ignores the module", files: []string{"src/go.mod"}, lay: ignoring("/src/")},
		{name: "a nested repository", lay: nestedRepo},
		{name: "a submodule not checked out", lay: func(tb testing.TB, dir string) {
			tb.Helper()
			nestedRepo(tb, dir)
			vcstest.Git(tb, dir, "add", "svc")
			if err := os.RemoveAll(filepath.Join(dir, "svc")); err != nil {
				tb.Fatal(err)
			}
			writeFiles(tb, dir, []string{"README.md"})
			if err := os.Mkdir(filepath.Join(dir, "svc"), 0o750); err != nil {
				tb.Fatal(err)
			}
		}},
		{name: "a sparse checkout", files: []string{"svc/go.mod"}, lay: sparseCheckout},
		{name: "a locked directory git does not track", lay: lockedModule},
		{name: "a module below the walk", files: []string{"a/b/c/d/e/f/g/h/i/go.mod"}},
		{name: "a module in a build directory", files: []string{"build/svc/go.mod"}},
		{name: "a module behind a link", link: "src"},
		{
			name: "a rust project with an ignored module", lay: ignoring("/src/"),
			files: []string{"Cargo.toml", "main.rs", "src/go.mod"},
		},
		{
			name: "a rust project with its own build output", isGone: true,
			files: []string{"Cargo.toml", "main.rs", "target/doc/a.js", "tools/a.py"},
		},
		{
			name: "only vendored sources", isGone: true,
			files: []string{"node_modules/a/go.mod", "vendor/a/a.go", "testdata/go.mod"},
		},
	}
}

func ignoring(line string) func(testing.TB, string) {
	return func(tb testing.TB, dir string) {
		tb.Helper()

		vcstest.Init(tb, dir)
		ignore := filepath.Join(dir, ".gitignore")
		if err := os.WriteFile(ignore, []byte(line+"\n"), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_KeepsSkillsOfAModuleDetectionMissed(t *testing.T) {
	for _, testCase := range unseenCases() {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			seeded := projectInstall(dir)
			seeded.languages = []string{"go"}
			if _, _, err := runCommand(t, &seeded); err != nil {
				t.Fatalf("first install: %v", err)
			}
			writeFiles(t, dir, testCase.files)
			if testCase.lay != nil {
				testCase.lay(t, dir)
			}
			if testCase.link != "" {
				outside := t.TempDir()
				writeFiles(t, outside, []string{"go.mod"})
				if err := os.Symlink(outside, filepath.Join(dir, testCase.link)); err != nil {
					t.Fatal(err)
				}
			}
			plain := projectInstall(dir)
			_, stderr, err := runCommand(t, &plain)
			if err != nil {
				t.Fatalf("second install: %v", err)
			}
			isKept := exists(t, dir, ".claude", "skills", "go-style", "SKILL.md")
			if isKept == testCase.isGone {
				t.Errorf("go-style kept = %t, want %t", isKept, !testCase.isGone)
			}
			if !testCase.isGone {
				assertFragment(t, "stderr", stderr, "no installed language skill is removed")
			}
		})
	}
}
