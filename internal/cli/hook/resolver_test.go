package hook

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestCommand_Resolver(t *testing.T) {
	t.Parallel()

	root, home := t.TempDir(), t.TempDir()
	extra := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(extra, []byte(`{"mcpServers":{"tracker":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded := func(string) (*projectfile.File, error) { return &projectfile.File{}, nil }
	failing := func(string) (*projectfile.File, error) { return nil, errors.New("bad yaml") }
	testCases := []struct {
		name       string
		env        flags.Environment
		load       func(string) (*projectfile.File, error)
		wantNil    bool
		wantServer bool
	}{
		{"no project dir means no resolver", flags.Environment{Home: home}, loaded, true, false},
		{
			"the hook's mcp config list is read",
			flags.Environment{Home: home, ProjectDir: root, MCPConfig: extra},
			loaded, false, true,
		},
		{
			"a config that fails to load still resolves",
			flags.Environment{Home: home, ProjectDir: root, MCPConfig: extra},
			failing, false, true,
		},
		{
			"no config files means no server",
			flags.Environment{Home: home, ProjectDir: root},
			loaded,
			false,
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := New(testCase.env).resolver(testCase.load)
			if (got == nil) != testCase.wantNil {
				t.Fatalf("resolver nil = %v, want %v", got == nil, testCase.wantNil)
			}
			if got != nil && got().MCP().Has("tracker") != testCase.wantServer {
				t.Errorf(
					"MCP().Has(tracker) = %v, want %v",
					got().MCP().Has("tracker"),
					testCase.wantServer,
				)
			}
		})
	}
}
