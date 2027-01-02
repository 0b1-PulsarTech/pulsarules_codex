package detect

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestFindUnseen_Set(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  []string
		listed []string
		absent []string
		want   []string
	}{
		{name: "nothing beyond the listing", files: []string{"a.py"}, listed: []string{"a.py"}},
		{name: "a source git ignores", files: []string{"src/a.go"}, want: []string{"go"}},
		{name: "a source not checked out", absent: []string{"lib/a.dart"}, want: []string{"dart"}},
		{
			name:  "a loose source beside a marker does not count",
			files: []string{"Cargo.toml", "a.rs", "b.py"}, listed: []string{"Cargo.toml", "a.rs"},
		},
		{
			name:   "a marker beside a marker counts",
			files:  []string{"Cargo.toml", "a.rs", "src/go.mod"},
			listed: []string{"Cargo.toml", "a.rs"}, want: []string{"go"},
		},
		{
			name: "a listed example still keeps its skills", files: []string{"examples/a.go"},
			listed: []string{"examples/a.go"}, want: []string{"go"},
		},
		{name: "build output holds no source", files: []string{"target/doc/a.js"}},
		{name: "a module in build output", files: []string{"build/go.mod"}, want: []string{"go"}},
		{
			name:   "dependencies and dot directories are not looked into",
			files:  []string{"node_modules/a/a.js", ".agents/a.py"},
			absent: []string{"vendor/a/a.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			for _, file := range testCase.files {
				writeMarker(t, root, file)
			}
			opts := Options{
				Lister: fakeLister{files: testCase.listed}, MaxDepth: DefaultMaxDepth,
				ListSkips: source.NewSkipSet(source.GitSkipDirs()),
				WalkSkips: source.NewSkipSet(source.DefaultSkipDirs()),
			}
			got, err := FindUnseen(root, opts, testCase.absent)
			if err != nil {
				t.Fatalf("FindUnseen: %v", err)
			}
			if got.IsPartial || !slices.Equal(got.Set.Strings(), testCase.want) {
				t.Errorf("unseen = %+v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFindUnseen_IsPartial(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		lister   Lister
		isLocked bool
		absent   []string
		want     bool
	}{
		{name: "a walk that read everything"},
		{name: "a listing that answered", lister: fakeLister{}},
		{
			name:   "a listing that failed",
			lister: fakeLister{err: errors.New("git unavailable")},
			want:   true,
		},
		{name: "a directory that cannot be read", isLocked: true, want: true},
		{
			name: "a locked directory the listing leaves out", lister: fakeLister{},
			isLocked: true, want: true,
		},
		{name: "a submodule not checked out", absent: []string{"lib/"}, want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeMarker(t, root, "svc/notes.txt")
			if testCase.isLocked {
				locked := filepath.Join(root, "svc")
				if err := os.Chmod(locked, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
			}
			opts := Options{Lister: testCase.lister, MaxDepth: DefaultMaxDepth}
			got, err := FindUnseen(root, opts, testCase.absent)
			if err != nil {
				t.Fatalf("FindUnseen: %v", err)
			}
			if got.IsPartial != testCase.want {
				t.Errorf("IsPartial = %v, want %v", got.IsPartial, testCase.want)
			}
		})
	}
}
