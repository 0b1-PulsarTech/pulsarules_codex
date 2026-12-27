package disk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, ModeFilePrivate); err != nil {
		t.Fatalf("write file: %v", err)
	}
	testCases := []struct {
		name string
		path string
		want bool
	}{
		{"directory", root, true},
		{"file", file, false},
		{"missing", filepath.Join(root, "missing"), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsDir(testCase.path); got != testCase.want {
				t.Fatalf("IsDir(%q) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}
