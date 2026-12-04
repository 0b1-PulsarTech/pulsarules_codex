package claudelocal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWire_DropsOurOldEntryWhenLocalScopeHoldsTheServer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		local Entry
	}{
		{"a user entry", Entry{Command: "mine"}},
		{"an equal-shaped user entry", Entry{Command: "gopls", Args: []string{"other"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			wiring, fake := newWiring(t)
			path := oldInstall(t, wiring.Base, "")
			fake.seed("gopls", testCase.local)

			if _, err := wiring.Wire(goplsServers()); err != nil {
				t.Fatalf("Wire: %v", err)
			}
			if _, statErr := os.Stat(path); statErr == nil {
				t.Error(".mcp.json still holds our old gopls entry")
			}
			if got := fake.entries["gopls"]; got.Command != testCase.local.Command {
				t.Errorf("local entry = %+v, want %+v untouched", got, testCase.local)
			}
			if len(fake.calls) != 0 {
				t.Errorf("claude calls = %v, want none", fake.calls)
			}
			if _, statErr := os.Stat(filepath.Join(wiring.Base, ".mcp.json")); statErr == nil {
				t.Error(".mcp.json exists")
			}
		})
	}
}
