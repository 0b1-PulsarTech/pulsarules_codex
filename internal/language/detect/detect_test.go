package detect

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type fakeLister struct {
	files []string
	err   error
}

func (fake fakeLister) ListFiles() ([]string, error) { return fake.files, fake.err }

func writeMarker(tb testing.TB, root, rel string) {
	tb.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tb.Fatalf("mkdir %q: %v", path, err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		tb.Fatalf("write %q: %v", path, err)
	}
}

func TestDetect_Walk(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files []string
		depth int
		want  []string
	}{
		{name: "empty tree", files: nil, depth: 3, want: nil},
		{name: "go module", files: []string{"go.mod"}, depth: 3, want: []string{"go"}},
		{
			name:  "vendored pubspec under node_modules is ignored",
			files: []string{"node_modules/x/pubspec.yaml", "node_modules/x/lib/a.dart"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "monorepo with go work and modules at depth 2",
			files: []string{"go.work", "apps/a/go.mod", "apps/b/go.mod"},
			depth: 3,
			want:  []string{"go"},
		},
		{
			name:  "marker at depth 4 is out at 3",
			files: []string{"a/b/c/d/go.mod"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "marker at depth 4 is in at 5",
			files: []string{"a/b/c/d/go.mod"},
			depth: 5,
			want:  []string{"go"},
		},
		{
			name:  "sources within marker depth plus four",
			files: []string{"pubspec.yaml", "a/b/c/d/x.dart"},
			depth: 3,
			want:  []string{"dart"},
		},
		{
			name:  "sources beyond marker depth plus four are not walked",
			files: []string{"pubspec.yaml", "a/b/c/d/e/x.dart"},
			depth: 3,
			want:  nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			for _, rel := range testCase.files {
				writeMarker(t, root, rel)
			}
			got, err := Detect(root, Options{MaxDepth: testCase.depth})
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if diff := got.Set.Strings(); !slices.Equal(diff, testCase.want) {
				t.Errorf("Detect(%v) = %v, want %v", testCase.files, diff, testCase.want)
			}
		})
	}
}

func TestDetect_UnreadableRoot(t *testing.T) {
	t.Parallel()

	got, err := Detect(filepath.Join(t.TempDir(), "no-such-dir"), Options{MaxDepth: 3})
	if err == nil {
		t.Fatalf("Detect on a missing root returned no error, set = %v", got.Set.Strings())
	}
	if !got.Set.Empty() {
		t.Fatalf("set = %v, want empty on error", got.Set.Strings())
	}
}

func TestDetect_Lister(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeMarker(t, root, "ignored/go.mod")
	lister := fakeLister{files: []string{"pubspec.yaml", "a/b/c/d/e/f/x.dart", "vendor/go.mod"}}
	got, err := Detect(root, Options{Lister: lister, MaxDepth: 3})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if want := []string{"dart"}; !slices.Equal(got.Set.Strings(), want) {
		t.Errorf(
			"set = %v, want %v: a listed tree is complete, ignored dirs are not read",
			got.Set.Strings(),
			want,
		)
	}
}

func TestDetect_ListerFailureFallsBackToWalk(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeMarker(t, root, "go.mod")
	lister := fakeLister{err: errors.New("not a git repository")}
	got, err := Detect(root, Options{Lister: lister, MaxDepth: 3})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if want := []string{"go"}; !slices.Equal(got.Set.Strings(), want) {
		t.Errorf("set = %v, want %v", got.Set.Strings(), want)
	}
}

func TestDetect_ListerHonoursSkips(t *testing.T) {
	t.Parallel()

	lister := fakeLister{files: []string{"build/go.mod", "gen/pubspec.yaml", "gen/a.dart"}}
	opts := Options{Lister: lister, MaxDepth: 3, ListSkips: source.NewSkipSet([]string{"gen"})}
	got, err := Detect(t.TempDir(), opts)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if want := []string{"go"}; !slices.Equal(got.Set.Strings(), want) {
		t.Errorf(
			"set = %v, want %v: build is kept, the configured gen is skipped",
			got.Set.Strings(),
			want,
		)
	}
}

func TestDetect_ListerPathsAreCleaned(t *testing.T) {
	t.Parallel()

	lister := fakeLister{files: []string{"./a/pubspec.yaml", "./a/lib/x.dart"}}
	got, err := Detect(t.TempDir(), Options{Lister: lister, MaxDepth: 3})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if want := []string{"dart"}; !slices.Equal(got.Set.Strings(), want) {
		t.Errorf("set = %v, want %v: dot slash paths are root relative", got.Set.Strings(), want)
	}
}

func TestDetect_ListerAndWalkBothFail(t *testing.T) {
	t.Parallel()

	listErr := errors.New("not a git repository")
	lister := fakeLister{err: listErr}
	missing := filepath.Join(t.TempDir(), "no-such-dir")
	_, err := Detect(missing, Options{Lister: lister, MaxDepth: 3})
	if !errors.Is(err, listErr) || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want both the lister error and the walk error", err)
	}
}

func TestDetect_FallbackWalkUsesTheWalkSkips(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		opts Options
		want []string
	}{
		{
			name: "the walk list skips build",
			opts: Options{
				WalkSkips: source.NewSkipSet([]string{"build"}),
				ListSkips: source.NewSkipSet([]string{"gen"}),
			},
			want: []string{},
		},
		{
			name: "the list skips alone do not hide build from a walk",
			opts: Options{
				WalkSkips: source.NewSkipSet([]string{"gen"}),
				ListSkips: source.NewSkipSet([]string{"build"}),
			},
			want: []string{"go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeMarker(t, root, "build/go.mod")
			testCase.opts.Lister = fakeLister{err: errors.New("not a git repository")}
			testCase.opts.MaxDepth = 3
			got, err := Detect(root, testCase.opts)
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if !slices.Equal(got.Set.Strings(), testCase.want) {
				t.Errorf("set = %v, want %v", got.Set.Strings(), testCase.want)
			}
		})
	}
}

func TestDetect_Unmarked(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files []string
		want  []string
	}{
		{name: "empty tree"},
		{name: "only unknown files", files: []string{"LICENSE", ".gitignore", "main.tf"}},
		{name: "go source without a module", files: []string{"a/b/main.go"}, want: []string{"go"}},
		{
			name:  "go module deeper than the limit",
			files: []string{"a/b/c/d/e/go.mod"},
			want:  []string{"go"},
		},
		{
			name:  "rust source without a manifest",
			files: []string{"src/main.rs"},
			want:  []string{"rust"},
		},
		{name: "tooling config is not javascript", files: []string{"eslint.config.js"}},
		{
			name: "examples and generated code decide nothing",
			files: []string{
				"examples/a.py", "docs/example/b.ts", "generated/c.go", "dist/d.js",
			},
		},
		{name: "tooling manifest alone is nothing", files: []string{"package.json"}},
		{name: "a recognized marker leaves it empty", files: []string{"go.mod", "tools/x.py"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Detect(t.TempDir(), Options{
				Lister: fakeLister{files: testCase.files}, MaxDepth: DefaultMaxDepth,
			})
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if !slices.Equal(got.Unmarked.Strings(), testCase.want) {
				t.Errorf("Unmarked = %v, want %v", got.Unmarked.Strings(), testCase.want)
			}
		})
	}
}
