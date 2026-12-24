package baseline

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirSource_Line(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("disk\n"), 0o600); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
	testCases := []struct {
		name     string
		contents map[string][]byte
		file     string
		line     int
		want     string
	}{
		{name: "line from disk", file: "a.go", line: 1, want: "disk"},
		{
			name:     "given content wins over disk",
			contents: map[string][]byte{"a.go": []byte("index\n")},
			file:     "a.go", line: 1, want: "index",
		},
		{name: "missing file", file: "b.go", line: 1},
		{name: "line out of range", file: "a.go", line: 9},
		{name: "finding with no file", line: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewDirSource(root, testCase.contents).Line(testCase.file, testCase.line)
			if got != testCase.want {
				t.Fatalf("Line = %q, want %q", got, testCase.want)
			}
		})
	}
}
