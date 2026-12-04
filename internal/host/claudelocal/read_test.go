package claudelocal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	t.Parallel()

	const project = "/work/acme"
	testCases := []struct {
		name string
		json string
		want map[string]Entry
	}{
		{"missing file", "", nil},
		{"malformed", `nope`, nil},
		{"other project only", `{"projects":{"/work/other":{"mcpServers":{"gopls":{}}}}}`, nil},
		{
			"local scope of the project",
			`{"mcpServers":{"user":{"command":"u"}},"projects":{"/work/acme":{"mcpServers":` +
				`{"gopls":{"command":"gopls","args":["mcp"],"env":{"A":"b"},"alwaysLoad":true}}}}}`,
			map[string]Entry{"gopls": {
				Command: "gopls", Args: []string{"mcp"}, Env: map[string]string{"A": "b"},
				AlwaysLoad: true,
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := filepath.Join(t.TempDir(), ".claude.json")
			if testCase.json != "" {
				if err := os.WriteFile(file, []byte(testCase.json), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}

			got := Read(file, project)

			if len(got) != len(testCase.want) {
				t.Fatalf("Read = %+v, want %+v", got, testCase.want)
			}
			for name, want := range testCase.want {
				if !got[name].Same(want) {
					t.Errorf("%s = %+v, want %+v", name, got[name], want)
				}
			}
		})
	}
}

func TestProjectKey(t *testing.T) {
	t.Parallel()

	top := t.TempDir()
	sub := filepath.Join(top, "pkg", "deep")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Mkdir(filepath.Join(top, ".git"), 0o750); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	want, err := filepath.EvalSymlinks(top)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if got := ProjectKey(sub); got != want {
		t.Errorf("ProjectKey(sub) = %q, want the repository top %q", got, want)
	}
}
