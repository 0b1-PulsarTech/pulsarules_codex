package gitexclude

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveKeepsSiblingProjectLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		removeAt string
		want     []string
		absent   []string
	}{
		{
			name:     "a sibling subdirectory keeps its lines",
			removeAt: "a",
			want:     []string{"/b/AGENTS.md", "/b/.mcp.json", "/.claude/"},
			absent:   []string{"/a/AGENTS.md", "/a/.mcp.json"},
		},
		{
			name:     "the top keeps every subdirectory line",
			removeAt: "",
			want:     []string{"/a/AGENTS.md", "/b/AGENTS.md", "/b/.mcp.json"},
			absent:   []string{"\n/.claude/"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, exclude := initRepo(t)
			for _, sub := range []string{"", "a", "b"} {
				base := filepath.Join(dir, sub)
				if err := os.MkdirAll(base, 0o750); err != nil {
					t.Fatal(err)
				}
				if _, err := Add(base, Plan{Targets: []string{"claude"}}); err != nil {
					t.Fatalf("add %q: %v", sub, err)
				}
			}
			if _, err := Remove(filepath.Join(dir, testCase.removeAt)); err != nil {
				t.Fatalf("remove: %v", err)
			}
			checker := removeCase{want: testCase.want, absent: testCase.absent}
			checker.check(t, readExclude(t, exclude))
		})
	}
}
