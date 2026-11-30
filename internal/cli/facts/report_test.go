package facts

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func TestDisplayPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		root string
		cwd  string
		home string
		want string
	}{
		{
			name: "the working directory",
			root: "/work/proj",
			cwd:  "/work/proj",
			home: "/home/user",
			want: ".",
		},
		{
			name: "under home",
			root: "/home/user/dev/proj",
			cwd:  "/elsewhere",
			home: "/home/user",
			want: "~/dev/proj",
		},
		{name: "home itself", root: "/home/user", cwd: "/elsewhere", home: "/home/user", want: "~"},
		{
			name: "outside home",
			root: "/opt/acme/proj",
			cwd:  "/elsewhere",
			home: "/home/user",
			want: "/opt/acme/proj",
		},
		{
			name: "a sibling sharing the prefix",
			root: "/work/acmex/proj",
			cwd:  "/e",
			home: "/work/acme",
			want: "/work/acmex/proj",
		},
		{name: "no home", root: "/opt/acme/proj", cwd: "/elsewhere", want: "/opt/acme/proj"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := filepath.ToSlash(displayPath(
				filepath.FromSlash(testCase.root),
				filepath.FromSlash(testCase.cwd),
				filepath.FromSlash(testCase.home),
			))
			if got != testCase.want {
				t.Errorf("displayPath() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestReport_NoAbsolutePathsAndNoneLanguages(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".mcp.json"),
		`{"mcpServers":{"nav":{"command":"/opt/acme/bin/gopls"},"remote":{"type":"http"}}}`)
	res := projectfacts.New(projectfacts.InputsFor(root, projectfacts.Env{}))

	var out bytes.Buffer
	if err := report(&out, "~/dev/proj", res); err != nil {
		t.Fatalf("report() = %v", err)
	}
	for _, want := range []string{
		"project: ~/dev/proj\n", "languages: none (origin detected)\n", "mcp: nav (command gopls)\n", "mcp: remote (command )\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "/opt/acme") || strings.Contains(out.String(), root) {
		t.Errorf("output leaks an absolute path:\n%s", out.String())
	}
}
