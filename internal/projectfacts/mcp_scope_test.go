package projectfacts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMCP_ScopeAndNameMatching(t *testing.T) {
	t.Parallel()

	const root = "/work/acme"
	testCases := []struct {
		name  string
		files []string
		want  bool
	}{
		{
			"server of another project",
			[]string{`{"projects":{"/work/other":{"mcpServers":{"tracker":{}}}}}`},
			false,
		},
		{
			"similarly named server",
			[]string{`{"mcpServers":{"tracker-dev":{},"my-tracker":{}}}`},
			false,
		},
		{
			"malformed first file does not hide the second",
			[]string{`nope`, `{"mcpServers":{"tracker":{}}}`},
			true,
		},
		{"second file carries it", []string{`{}`, `{"mcpServers":{"tracker":{}}}`}, true},
		{"servers of the wrong type", []string{`{"mcpServers":["tracker"]}`}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			files := make([]string, 0, len(testCase.files))
			for idx, body := range testCase.files {
				file := filepath.Join(dir, "cfg"+string(rune('a'+idx))+".json")
				writeFile(t, file, body)
				files = append(files, file)
			}

			got := New(Inputs{Root: root, MCPFiles: files}).MCP().Has("tracker")

			if got != testCase.want {
				t.Errorf("Has(tracker) = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMCP_LocalScopeIsKeyedByTheRepositoryTop(t *testing.T) {
	t.Parallel()

	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	sub := filepath.Join(top, "pkg", "sub")
	if err = os.MkdirAll(filepath.Join(top, ".git"), 0o750); err != nil {
		t.Fatalf("git dir: %v", err)
	}
	if err = os.MkdirAll(sub, 0o750); err != nil {
		t.Fatalf("sub dir: %v", err)
	}
	file := filepath.Join(top, "claude.json")
	writeFile(t, file, `{"projects":{"`+top+`":{"mcpServers":{"gopls":{"command":"gopls"}}}}}`)

	got := New(Inputs{Root: sub, MCPFiles: []string{file}}).MCP().Has("gopls")

	if !got {
		t.Error("Has(gopls) = false for a subdirectory of the repository that holds the entry")
	}
}
