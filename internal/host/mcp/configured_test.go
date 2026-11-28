package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConfigured(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		project string
		user    string
		want    []string
	}{
		{name: "nothing configured"},
		{name: "project file", project: `{"mcpServers":{"gopls":{}}}`, want: []string{"gopls"}},
		{name: "user scope", user: `{"mcpServers":{"acme":{}}}`, want: []string{"acme"}},
		{
			name: "user local scope for this project",
			user: `{"projects":{"PROJECT":{"mcpServers":{"acme":{}}},"/other":{"mcpServers":{"zed":{}}}}}`,
			want: []string{"acme"},
		},
		{name: "malformed files count as not configured", project: "{bad", user: "{bad"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			userFile := filepath.Join(dir, "claude.json")
			projectDir := filepath.Join(dir, "proj")
			if err := os.MkdirAll(projectDir, 0o750); err != nil {
				t.Fatal(err)
			}
			if testCase.project != "" {
				writeFile(t, filepath.Join(projectDir, ".mcp.json"), testCase.project)
			}
			if testCase.user != "" {
				writeFile(t, userFile, strings.ReplaceAll(testCase.user, "PROJECT", projectDir))
			}
			got := Configured(projectDir, userFile)
			names := make([]string, 0, len(got))
			for name := range got {
				names = append(names, name)
			}
			slices.Sort(names)
			if !slices.Equal(names, testCase.want) {
				t.Errorf("Configured() = %v, want %v", names, testCase.want)
			}
		})
	}
}

func TestMissingWarnings(t *testing.T) {
	t.Parallel()

	uses := []Use{
		{Skill: "a-skill", Server: "gopls"},
		{Skill: "b-skill", Server: "gopls"},
		{Skill: "b-skill", Server: "acme"},
	}
	testCases := []struct {
		name       string
		configured map[string]bool
		want       []string
	}{
		{
			name: "all missing: one line per server",
			want: []string{
				"warning: skill b-skill uses MCP server acme, which this project does not configure",
				"warning: skill a-skill uses MCP server gopls, which this project does not configure",
			},
		},
		{
			name:       "configured server is silent",
			configured: map[string]bool{"gopls": true},
			want: []string{
				"warning: skill b-skill uses MCP server acme, which this project does not configure",
			},
		},
		{name: "all configured", configured: map[string]bool{"gopls": true, "acme": true}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := MissingWarnings(
				uses,
				testCase.configured,
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Errorf("MissingWarnings() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestConfigured_SymlinkedProjectDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o750); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	userFile := filepath.Join(dir, "claude.json")
	writeFile(t, userFile, `{"projects":{"`+target+`":{"mcpServers":{"acme":{}}}}}`)
	if got := Configured(link, userFile); !got["acme"] {
		t.Errorf("Configured(link) = %v, want the local-scope server under the target path", got)
	}
}
