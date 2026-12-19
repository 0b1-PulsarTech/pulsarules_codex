package hookset

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func compactJSON(tb testing.TB, raw []byte) string {
	tb.Helper()

	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		tb.Fatalf("compact %s: %v", raw, err)
	}
	return out.String()
}

func wireSeedIdempotently(tb testing.TB, seed string) string {
	tb.Helper()

	claudeDir := filepath.Join(tb.TempDir(), ".claude")
	path := filepath.Join(claudeDir, "settings.json")
	seedFile(tb, path, seed)
	wireTwice(tb, claudeDir, "settings.json")
	first, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		tb.Fatalf("read: %v", err)
	}
	wireTwice(tb, claudeDir, "settings.json")
	second, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		tb.Fatalf("read: %v", err)
	}
	if !bytes.Equal(first, second) {
		tb.Fatalf("second install changed the file:\n%s\n--\n%s", first, second)
	}
	return path
}

func TestWire_PreservesForeignKeys(t *testing.T) {
	t.Parallel()

	const (
		sessionStartGroup = `{"hooks":[{"type":"command","command":` +
			`"bash \"$CLAUDE_PROJECT_DIR/.claude/hooks/skill-router-reminder.sh\" session-start"}]}`
		userPromptGroup = `{"hooks":[{"type":"command","command":` +
			`"bash \"$CLAUDE_PROJECT_DIR/.claude/hooks/skill-router-reminder.sh\" user-prompt"}]}`
	)

	testCases := []struct {
		name       string
		seed       string
		wantRoot   map[string]string
		wantEvents map[string]string
	}{
		{
			name: "async hook entry and invented keys at every level",
			seed: `{
  "inventedRoot": {"deep": [1, 2]},
  "hooks": {
    "UserPromptSubmit": [{
      "matcher": "x",
      "inventedGroup": true,
      "hooks": [{"type": "command", "command": "orca notify", "async": true, "inventedCmd": "keep"}]
    }]
  }
}`,
			wantRoot: map[string]string{"inventedRoot": `{"deep":[1,2]}`},
			wantEvents: map[string]string{
				"UserPromptSubmit": `[{"matcher":"x","hooks":[{"type":"command","command":"orca notify",` +
					`"async":true,"inventedCmd":"keep"}],"inventedGroup":true},` + userPromptGroup + `]`,
			},
		},
		{
			name: "foreign command beside the pulsarules one in a shared group",
			seed: `{"hooks": {"SessionStart": [{"hooks": [
  {"type": "command", "command": "bash .claude/hooks/skill-router-reminder.sh old", "async": true},
  {"type": "command", "command": "other", "timeout": 5, "async": true}
]}]}}`,
			wantEvents: map[string]string{
				"SessionStart": `[{"hooks":[{"type":"command","command":"other","timeout":5,` +
					`"async":true}]},` + sessionStartGroup + `]`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := wireSeedIdempotently(t, testCase.seed)
			settings := readTopLevel(t, path)
			for key, want := range testCase.wantRoot {
				if got := compactJSON(t, settings[key]); got != want {
					t.Errorf("root %q = %s, want %s", key, got, want)
				}
			}
			var events map[string]json.RawMessage
			if err := json.Unmarshal(settings["hooks"], &events); err != nil {
				t.Fatalf("hooks: %v", err)
			}
			for event, want := range testCase.wantEvents {
				if got := compactJSON(t, events[event]); got != want {
					t.Errorf("event %q = %s, want %s", event, got, want)
				}
			}
		})
	}
}
