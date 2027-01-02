package disk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolved(t *testing.T) {
	t.Parallel()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if err = os.Symlink(root, filepath.Join(root, "link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	testCases := []struct{ name, path, want string }{
		{name: "a link is followed", path: filepath.Join(root, "link"), want: root},
		{
			name: "a missing path comes back clean",
			path: root + "/gone/../none", want: filepath.Join(root, "none"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Resolved(testCase.path); got != testCase.want {
				t.Fatalf("Resolved = %q, want %q", got, testCase.want)
			}
		})
	}
}
