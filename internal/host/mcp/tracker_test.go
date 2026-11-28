package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func readTrackerFile(t *testing.T, repoDir string) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("read .mcp.json: %v", err)
	}
	var doc struct {
		Servers map[string]json.RawMessage `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse .mcp.json: %v", err)
	}
	return doc.Servers
}

func TestWriteTracker(t *testing.T) {
	t.Parallel()

	own := `{"type":"http","url":"${TRACKER_URL}/mcp","headers":{"Authorization":"Bearer ${TRACKER_TOKEN}"}}`
	testCases := []struct {
		name      string
		seed      string
		wantAdded bool
		wantLific string
		wantKept  string
	}{
		{name: "fresh file", wantAdded: true, wantLific: own},
		{
			name:      "keeps other servers",
			seed:      `{"mcpServers":{"gopls":{"command":"gopls"}}}`,
			wantAdded: true, wantLific: own, wantKept: "gopls",
		},
		{
			name:      "never replaces a user entry",
			seed:      `{"mcpServers":{"tracker":{"type":"http","url":"https://own.example.test/mcp"}}}`,
			wantAdded: false,
			wantLific: `{"type":"http","url":"https://own.example.test/mcp"}`,
		},
		{
			name:      "our own entry is idempotent",
			seed:      `{"mcpServers":{"tracker":` + own + `}}`,
			wantLific: own,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			if testCase.seed != "" {
				path := filepath.Join(repoDir, ".mcp.json")
				if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			added, err := WriteTracker(repoDir, gitignore.ModeGitignore)
			if err != nil {
				t.Fatalf("WriteTracker: %v", err)
			}
			if added != testCase.wantAdded {
				t.Errorf("added = %v, want %v", added, testCase.wantAdded)
			}
			servers := readTrackerFile(t, repoDir)
			var compact bytes.Buffer
			if err = json.Compact(&compact, servers["tracker"]); err != nil {
				t.Fatal(err)
			}
			if compact.String() != testCase.wantLific {
				t.Errorf("tracker = %s, want %s", compact.String(), testCase.wantLific)
			}
			if _, kept := servers[testCase.wantKept]; testCase.wantKept != "" && !kept {
				t.Errorf("server %q was dropped", testCase.wantKept)
			}
		})
	}
}

func TestWriteTracker_Unparseable(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteTracker(repoDir, gitignore.ModeGitignore); err == nil {
		t.Fatal("WriteTracker() error = nil, want a parse error")
	}
	if got, _ := os.ReadFile(path); string(got) != "{not json" {
		t.Errorf("file was rewritten: %q", got)
	}
}

func TestRemove_TrackerEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		tracker  string
		wantGone bool
	}{
		{
			name:     "ours is removed",
			tracker:  `{"type":"http","url":"${TRACKER_URL}/mcp","headers":{"Authorization":"Bearer ${TRACKER_TOKEN}"}}`,
			wantGone: true,
		},
		{
			name:    "a user entry stays",
			tracker: `{"type":"http","url":"https://own.example.test/mcp"}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			seed := `{"mcpServers":{"tracker":` + testCase.tracker + `,"mine":{"command":"x"}}}`
			if err := os.WriteFile(
				filepath.Join(repoDir, ".mcp.json"),
				[]byte(seed),
				0o600,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := Remove(repoDir); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			servers := readTrackerFile(t, repoDir)
			if _, present := servers["tracker"]; present == testCase.wantGone {
				t.Errorf("tracker present = %v, wantGone %v", present, testCase.wantGone)
			}
			if _, kept := servers["mine"]; !kept {
				t.Error("user server mine was removed")
			}
		})
	}
}

func TestWriteTracker_Failures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		setup func(t *testing.T, repoDir string)
	}{
		{
			name: "malformed mcp json",
			setup: func(t *testing.T, repoDir string) {
				t.Helper()
				path := filepath.Join(repoDir, ".mcp.json")
				if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "mcpServers of the wrong shape",
			setup: func(t *testing.T, repoDir string) {
				t.Helper()
				path := filepath.Join(repoDir, ".mcp.json")
				if err := os.WriteFile(path, []byte(`{"mcpServers":[1]}`), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "directory not writable",
			setup: func(t *testing.T, repoDir string) {
				t.Helper()
				if err := os.Chmod(repoDir, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(repoDir, 0o700) })
			},
		},
		{
			name: "gitignore is a directory",
			setup: func(t *testing.T, repoDir string) {
				t.Helper()
				if err := os.Mkdir(filepath.Join(repoDir, ".gitignore"), 0o700); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			testCase.setup(t, repoDir)
			added, err := WriteTracker(repoDir, gitignore.ModeGitignore)
			if err == nil || added {
				t.Fatalf("WriteTracker() = %v, %v, want a failure", added, err)
			}
		})
	}
}

func TestIsOwnTracker_Unparseable(t *testing.T) {
	t.Parallel()

	if isOwnTracker(json.RawMessage(`[1]`)) {
		t.Error("isOwnTracker accepted a non-object")
	}
}

func TestUnsetTrackerEnv(t *testing.T) {
	testCases := []struct {
		name  string
		url   string
		token string
		want  []string
	}{
		{name: "both set", url: "https://svc.example.test", token: "x"},
		{name: "url unset", token: "x", want: []string{"TRACKER_URL"}},
		{name: "token unset", url: "https://svc.example.test", want: []string{"TRACKER_TOKEN"}},
		{name: "both unset", want: []string{"TRACKER_URL", "TRACKER_TOKEN"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("TRACKER_URL", testCase.url)
			t.Setenv("TRACKER_TOKEN", testCase.token)
			if got := UnsetTrackerEnv(); !slices.Equal(got, testCase.want) {
				t.Errorf("UnsetTrackerEnv() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestWriteTracker_ExcludeModeWritesNoGitignore(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	if _, err := WriteTracker(repoDir, gitignore.ModeExclude); err != nil {
		t.Fatalf("WriteTracker: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(repoDir, ".gitignore")); !os.IsNotExist(statErr) {
		t.Errorf(".gitignore stat err = %v, want not exist", statErr)
	}
}
