package antigravity

import (
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func installGopls(t *testing.T, scope Scope) []string {
	t.Helper()
	servers := []mcpserver.Server{{Name: "gopls", Command: "gopls", Args: []string{"mcp"}}}
	_, clashed, err := WriteMCP(scope, servers, gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("WriteMCP: %v", err)
	}
	return clashed
}

func readBytes(t *testing.T, path string) (content string, exists bool) {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if os.IsNotExist(err) {
		return "", false
	}
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	return string(raw), true
}

func TestMCPRoundTripKeepsUserFile(t *testing.T) {
	t.Parallel()

	const userServer = "{\n  \"mcpServers\": {\n    \"gopls\": {\n      \"command\": " +
		"\"/opt/acme/gopls\",\n      \"args\": [\n        \"serve\"\n      ]\n    }\n  }\n}\n"
	const userOther = "{\n  \"mcpServers\": {\n    \"theirs\": {\n      \"command\": " +
		"\"/opt/acme/theirs\"\n    }\n  },\n  \"theme\": \"dark\"\n}\n"
	testCases := []struct {
		name     string
		seed     string
		hasSeed  bool
		wantFile bool
	}{
		{name: "user server under our name", seed: userServer, hasSeed: true, wantFile: true},
		{name: "zero byte file", seed: "", hasSeed: true, wantFile: true},
		{name: "empty section", seed: `{"mcpServers":{}}`, hasSeed: true, wantFile: true},
		{name: "other servers and settings", seed: userOther, hasSeed: true, wantFile: true},
		{name: "no file: install created it", wantFile: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Base: t.TempDir(), Global: true}
			if testCase.hasSeed {
				seedFile(t, scope.MCP(), testCase.seed)
			}
			for range 2 {
				installGopls(t, scope)
			}
			if _, err := RemoveMCP(scope); err != nil {
				t.Fatalf("RemoveMCP: %v", err)
			}
			got, exists := readBytes(t, scope.MCP())
			if exists != testCase.wantFile || got != testCase.seed {
				t.Errorf("file = %q (exists %v), want %q (exists %v)",
					got, exists, testCase.seed, testCase.wantFile)
			}
			leftover, err := os.ReadDir(scope.Root())
			if !testCase.wantFile && err == nil && len(leftover) != 0 {
				t.Errorf("leftover entries in %q: %v", scope.Root(), leftover)
			}
		})
	}
}

func TestRemoveMCPAcceptsZeroByteFile(t *testing.T) {
	t.Parallel()

	scope := Scope{Base: t.TempDir(), Global: true}
	seedFile(t, scope.MCP(), "")
	changed, err := RemoveMCP(scope)
	if err != nil || changed {
		t.Errorf("RemoveMCP = %v, %v, want false, nil", changed, err)
	}
}

func TestMCPForeignCwdEntryIsNotOurs(t *testing.T) {
	t.Parallel()

	const seed = "{\n  \"mcpServers\": {\n    \"gopls\": {\n      \"command\": \"gopls\",\n" +
		"      \"args\": [\n        \"mcp\"\n      ],\n      \"cwd\": \"/work/acme/other\"\n" +
		"    }\n  }\n}\n"
	scope := Scope{Base: t.TempDir()}
	seedFile(t, scope.MCP(), seed)
	changed, err := RemoveMCP(scope)
	if err != nil || changed {
		t.Errorf("RemoveMCP = %v, %v, want false, nil", changed, err)
	}
	if got, _ := readBytes(t, scope.MCP()); got != seed {
		t.Errorf("file = %q, want it untouched", got)
	}
	if clashed := installGopls(t, scope); !slices.Equal(clashed, []string{"gopls"}) {
		t.Errorf("clashed = %v, want [gopls]", clashed)
	}
	if got, _ := readBytes(t, scope.MCP()); got != seed {
		t.Errorf("file after install = %q, want it untouched", got)
	}
}
