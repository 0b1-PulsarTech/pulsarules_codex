package mcpconfig

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

type loadCase struct {
	name    string
	content string
	user    string
	want    projectfile.MCPEntry
	warns   bool
}

func loadCases() []loadCase {
	return []loadCase{
		{name: "no project file"},
		{
			name:    "opted in",
			content: "version: 1\nmcp:\n  tracker: true\n",
			want:    projectfile.MCPEntry{Tracker: true},
		},
		{name: "not opted in", content: "version: 1\npreset: strict\n"},
		{name: "broken file is not an opt-in", content: "version: 1\nmcp: {other: true}\n"},
		{
			name:    "custom names from the project file",
			content: "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			want:    projectfile.MCPEntry{Tracker: true, TrackerServer: new("acme-tracker")},
		},
		{
			name:    "names from the user layer",
			user:    "version: 1\nmcp: {tracker_server: acme-tracker, tracker_url_env: ACME_URL}\n",
			content: "version: 1\nmcp: {tracker: true}\n",
			want: projectfile.MCPEntry{
				Tracker: true, TrackerServer: new("acme-tracker"), TrackerURLEnv: new("ACME_URL"),
			},
		},
		{
			name:    "an unrelated bad user key keeps the project opt-in",
			user:    "version: 1\nbogus_key: true\n",
			content: "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			want:    projectfile.MCPEntry{Tracker: true, TrackerServer: new("acme-tracker")},
			warns:   true,
		},
		{
			name:    "an invalid user server name keeps the project opt-in",
			user:    "version: 1\nmcp: {tracker_server: \"bad name\"}\n",
			content: "version: 1\nmcp: {tracker: true}\n",
			want:    projectfile.MCPEntry{Tracker: true},
			warns:   true,
		},
		{
			name: "a user tracker flag alone is not an opt-in",
			user: "version: 1\nmcp: {tracker: true}\n",
		},
		{
			name:    "a user tracker flag does not opt in a project that did not",
			user:    "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			content: "version: 1\npreset: strict\n",
			want:    projectfile.MCPEntry{TrackerServer: new("acme-tracker")},
		},
		{
			name:    "an invalid name rejects the whole file",
			content: "version: 1\nmcp: {tracker: true, tracker_server: \"a b\"}\n",
		},
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()

	for _, testCase := range loadCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, userDir := t.TempDir(), t.TempDir()
			if testCase.content != "" {
				path := filepath.Join(dir, ".pulsarules.yaml")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if testCase.user != "" {
				userFile := filepath.Join(userDir, "pulsarules", "pulsarules.yaml")
				if err := os.MkdirAll(filepath.Dir(userFile), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(userFile, []byte(testCase.user), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var warn bytes.Buffer
			if got := Load(dir, userDir, &warn); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("Load() = %+v, want %+v", got, testCase.want)
			}
			gotWarn := strings.Contains(warn.String(), "user config")
			if gotWarn != testCase.warns {
				t.Errorf("warning = %q, want a user config warning: %v",
					warn.String(), testCase.warns)
			}
		})
	}
}
