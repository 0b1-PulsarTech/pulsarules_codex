package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

func TestWireTrackerMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		tracker  bool
		global   bool
		seed     string
		wantFile bool
		wantNote bool
	}{
		{name: "not opted in", tracker: false},
		{name: "opted in", tracker: true, wantFile: true, wantNote: true},
		{name: "global install never writes a project file", tracker: true, global: true},
		{
			name: "user entry kept, no note", tracker: true, wantFile: true,
			seed: `{"mcpServers":{"tracker":{"type":"http","url":"https://own.example.test/mcp"}}}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			path := filepath.Join(base, ".mcp.json")
			if testCase.seed != "" {
				if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.TrackerMCP = testCase.tracker
			ctx.Global = testCase.global

			var report Report
			if err := wireTrackerMCP(ctx, &report); err != nil {
				t.Fatalf("wireTrackerMCP: %v", err)
			}
			raw, readErr := os.ReadFile(path)
			if (readErr == nil) != testCase.wantFile {
				t.Errorf("file present = %v, want %v", readErr == nil, testCase.wantFile)
			}
			if testCase.seed == "" && testCase.wantFile &&
				!strings.Contains(string(raw), "${TRACKER_TOKEN}") {
				t.Errorf(".mcp.json = %s, want the token reference", raw)
			}
			noted := strings.Contains(strings.Join(report.Notes, "\n"), "tracker")
			if noted != testCase.wantNote {
				t.Errorf("tracker note = %v, want %v (%q)", noted, testCase.wantNote, report.Notes)
			}
		})
	}
}

func TestWireClaudeMCP_WiresTracker(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.TrackerMCP = true

	var report Report
	if err := wireClaudeMCP(ctx, filepath.Join(base, ".claude", "skills"), &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, ".mcp.json")); err != nil {
		t.Errorf("install did not write the tracker entry: %v", err)
	}
}

func TestWireTrackerMCP_CustomNames(t *testing.T) {
	t.Setenv("ACME_TRACKER_URL", "")
	t.Setenv("ACME_TRACKER_TOKEN", "x")
	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.TrackerMCP = true
	ctx.Tracker = trackername.Names{
		Server: "acme-tracker", URLEnv: "ACME_TRACKER_URL", TokenEnv: "ACME_TRACKER_TOKEN",
	}

	var report Report
	if err := wireTrackerMCP(ctx, &report); err != nil {
		t.Fatalf("wireTrackerMCP: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(base, ".mcp.json"))
	if err != nil {
		t.Fatalf("read .mcp.json: %v", err)
	}
	if !strings.Contains(string(raw), `"acme-tracker"`) ||
		!strings.Contains(string(raw), "${ACME_TRACKER_TOKEN}") {
		t.Errorf(".mcp.json = %s, want the custom server and token variable", raw)
	}
	text := strings.Join(report.Notes, "\n") + strings.Join(report.Warnings, "\n")
	for _, want := range []string{"ACME_TRACKER_URL is not set", "acme-tracker MCP server"} {
		if !strings.Contains(text, want) {
			t.Errorf("report %q lacks %q", text, want)
		}
	}
}
