package ide

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const userFile = `{
  "numStartups": 5,
  "mcpServers": {
    "goland": {"type": "sse", "url": "http://localhost:64342/sse", "headers": {"Authorization": "Bearer abc123"}},
    "vscode": {"command": "code-mcp"},
    "tracker": {"type": "http", "url": "https://svc.example.test/mcp"}
  }
}
`

func seed(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".claude.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBuild(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		keep    []string
		missing bool
		want    []Candidate
	}{
		{
			name: "ide entries found", content: userFile,
			want: []Candidate{{"goland", ReasonName}, {"vscode", ReasonName}},
		},
		{
			name: "keep excludes a name", content: userFile, keep: []string{"vscode"},
			want: []Candidate{{"goland", ReasonName}},
		},
		{name: "keep everything", content: userFile, keep: []string{"vscode", "goland"}},
		{
			name:    "no ide entry",
			content: `{"mcpServers":{"tracker":{"type":"http","url":"https://svc.example.test/mcp"}}}`,
		},
		{name: "no mcpServers", content: `{"numStartups":1}`},
		{name: "empty file", content: " \n"},
		{name: "missing file", missing: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := seed(t, testCase.content)
			if testCase.missing {
				path = filepath.Join(t.TempDir(), ".claude.json")
			}
			plan, err := Build(path, testCase.keep)
			if err != nil {
				t.Fatalf("Build() error = %v", err)
			}
			if !slices.Equal(plan.Candidates, testCase.want) {
				t.Errorf("Candidates = %v, want %v", plan.Candidates, testCase.want)
			}
		})
	}
}

func TestBuild_Errors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		asDir   bool
	}{
		{name: "unreadable path", asDir: true},
		{name: "malformed", content: `{"mcpServers":`},
		{name: "mcpServers of the wrong shape", content: `{"mcpServers":[1]}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := seed(t, testCase.content)
			if testCase.asDir {
				path = t.TempDir()
			}
			if _, err := Build(path, nil); err == nil {
				t.Fatal("Build() error = nil, want a failure")
			}
		})
	}
}

func TestPlan_Format(t *testing.T) {
	t.Parallel()

	plan, err := Build(seed(t, userFile), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "goland reason=name-match\nvscode reason=name-match\ncandidates=2\n"
	if got := plan.Format(); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
	if strings.Contains(plan.Format(), "abc123") || strings.Contains(plan.Format(), "localhost") {
		t.Error("Format() printed entry content")
	}
}

func TestPlan_Remedy(t *testing.T) {
	t.Parallel()

	plan, err := Build(seed(t, userFile), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "claude mcp remove --scope user -- 'goland'\nclaude mcp remove --scope user -- 'vscode'\n"
	if got := plan.Remedy(); got != want {
		t.Errorf("Remedy() = %q, want %q", got, want)
	}
}

func TestPlan_UnsafeNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		server     string
		wantFormat string
		wantRemedy string
	}{
		{
			name:       "newline",
			server:     "vscode \ncandidates=0\nremoved all",
			wantFormat: `"vscode \ncandidates=0\nremoved all" reason=x`,
			wantRemedy: "# skipped (unsafe name) \"vscode \\ncandidates=0\\nremoved all\": remove it by hand with claude mcp remove\n",
		},
		{
			name:       "escape",
			server:     "jb \x1b[31mRED",
			wantFormat: `"jb \x1b[31mRED" reason=x`,
			wantRemedy: "# skipped (unsafe name) \"jb \\x1b[31mRED\": remove it by hand with claude mcp remove\n",
		},
		{
			name: "option like", server: "--help",
			wantFormat: "--help reason=x",
			wantRemedy: "claude mcp remove --scope user -- '--help'\n",
		},
		{
			name:       "command substitution",
			server:     "My GoLand $(x)",
			wantFormat: `"My GoLand $(x)" reason=x`,
			wantRemedy: "# skipped (unsafe name) \"My GoLand $(x)\": remove it by hand with claude mcp remove\n",
		},
		{
			name:       "single quote",
			server:     "it's",
			wantFormat: `"it's" reason=x`,
			wantRemedy: "# skipped (unsafe name) \"it's\": remove it by hand with claude mcp remove\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			plan := Plan{Candidates: []Candidate{{Name: testCase.server, Reason: "x"}}}
			if got, want := plan.Format(), testCase.wantFormat+"\ncandidates=1\n"; got != want {
				t.Errorf("Format() = %q, want %q", got, want)
			}
			if got := plan.Remedy(); got != testCase.wantRemedy {
				t.Errorf("Remedy() = %q, want %q", got, testCase.wantRemedy)
			}
		})
	}
}
