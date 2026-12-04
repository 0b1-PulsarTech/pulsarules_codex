package antigravity

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

type configFile struct {
	Servers map[string]struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
		Cwd     string   `json:"cwd"`
	} `json:"mcpServers"`
	Theme string `json:"theme"`
}

func readConfig(t *testing.T, path string) configFile {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	var cfg configFile
	if err = json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse %q: %v", path, err)
	}
	return cfg
}

func TestWriteMCP(t *testing.T) {
	t.Parallel()

	servers := []mcpserver.Server{{Name: "gopls", Command: "gopls", Args: []string{"mcp"}}}
	testCases := []struct {
		name    string
		global  bool
		blank   bool
		wantCwd string
	}{
		{name: "project pins the repo as cwd", wantCwd: "BASE"},
		{name: "global omits cwd", global: true, wantCwd: ""},
		{name: "global over a blank file", global: true, blank: true, wantCwd: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			scope := Scope{Base: base, Global: testCase.global}
			if testCase.blank {
				seedFile(t, scope.MCP(), "")
			}
			wired, _, err := WriteMCP(scope, servers, gitignore.ModeGitignore)
			if err != nil {
				t.Fatalf("WriteMCP: %v", err)
			}
			if !slices.Equal(wired, []string{"gopls"}) {
				t.Errorf("wired = %v, want [gopls]", wired)
			}
			wantCwd := testCase.wantCwd
			if wantCwd == "BASE" {
				wantCwd = base
			}
			got := readConfig(t, scope.MCP()).Servers["gopls"]
			if got.Command != "gopls" || got.Cwd != wantCwd ||
				!slices.Equal(got.Args, []string{"mcp"}) {
				t.Errorf("entry = %+v, want gopls mcp cwd %q", got, wantCwd)
			}
		})
	}
}

func TestMCPUnparseableFileIsLeftAlone(t *testing.T) {
	t.Parallel()

	servers := []mcpserver.Server{{Name: "gopls", Command: "gopls"}}
	testCases := []struct {
		name string
		run  func(scope Scope) error
	}{
		{
			name: "write",
			run: func(scope Scope) error {
				_, _, err := WriteMCP(scope, servers, gitignore.ModeGitignore)
				return err
			},
		},
		{
			name: "remove",
			run: func(scope Scope) error {
				_, err := RemoveMCP(scope)
				return err
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Base: t.TempDir(), Global: true}
			const broken = "{not json"
			seedFile(t, scope.MCP(), broken)
			if err := testCase.run(scope); !errors.Is(err, jsondoc.ErrUnparseable) {
				t.Errorf("err = %v, want ErrUnparseable", err)
			}
			got, err := os.ReadFile(scope.MCP()) //nolint:gosec // temp dir.
			if err != nil || string(got) != broken {
				t.Errorf("file = %q (%v), want it untouched", got, err)
			}
		})
	}
}

func TestRemoveMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		global      bool
		seed        string
		wantChanged bool
		wantFile    bool
		wantKept    []string
	}{
		{
			name:        "only our entry with no install record: the file stays",
			global:      true,
			seed:        `{"mcpServers":{"gopls":{"command":"gopls","args":["mcp"]}}}`,
			wantChanged: true,
			wantFile:    true,
		},
		{
			name:   "a user entry sharing our name with another command stays",
			global: true,
			seed: `{"mcpServers":{"gopls":{"command":"/opt/acme/mine"},` +
				`"theirs":{"command":"x"}},"theme":"dark"}`,
			wantFile: true,
			wantKept: []string{"gopls", "theirs"},
		},
		{
			name:        "ours is removed and the rest survives",
			global:      true,
			seed:        `{"mcpServers":{"gopls":{"command":"gopls"},"theirs":{"command":"x"}}}`,
			wantChanged: true,
			wantFile:    true,
			wantKept:    []string{"theirs"},
		},
		{name: "no file is a no-op", global: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Base: t.TempDir(), Global: testCase.global}
			if testCase.seed != "" {
				seedFile(t, scope.MCP(), testCase.seed)
			}
			changed, err := RemoveMCP(scope)
			if err != nil {
				t.Fatalf("RemoveMCP: %v", err)
			}
			if changed != testCase.wantChanged {
				t.Errorf("changed = %v, want %v", changed, testCase.wantChanged)
			}
			_, statErr := os.Stat(scope.MCP())
			if exists := statErr == nil; exists != testCase.wantFile {
				t.Fatalf("file exists = %v, want %v", exists, testCase.wantFile)
			}
			if !testCase.wantFile {
				return
			}
			cfg := readConfig(t, scope.MCP())
			names := make([]string, 0, len(cfg.Servers))
			for name := range cfg.Servers {
				names = append(names, name)
			}
			slices.Sort(names)
			if !slices.Equal(names, testCase.wantKept) {
				t.Errorf("servers left = %v, want %v", names, testCase.wantKept)
			}
		})
	}
}
