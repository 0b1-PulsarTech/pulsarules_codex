package mcp

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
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
			added, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore)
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
	if _, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore); err == nil {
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
			added, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore)
			if err == nil || added {
				t.Fatalf("WriteTracker() = %v, %v, want a failure", added, err)
			}
		})
	}
}

func TestIsOwnShape_Unparseable(t *testing.T) {
	t.Parallel()

	if isOwnShape(json.RawMessage(`[1]`)) {
		t.Error("isOwnShape accepted a non-object")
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
			if got := UnsetTrackerEnv(trackername.Names{}); !slices.Equal(got, testCase.want) {
				t.Errorf("UnsetTrackerEnv(trackername.Names{}) = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestWriteTracker_ExcludeModeWritesNoGitignore(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	if _, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeExclude); err != nil {
		t.Fatalf("WriteTracker: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(repoDir, ".gitignore")); !os.IsNotExist(statErr) {
		t.Errorf(".gitignore stat err = %v, want not exist", statErr)
	}
}

func customNames() trackername.Names {
	return trackername.Names{
		Server: "acme-tracker", URLEnv: "ACME_TRACKER_URL", TokenEnv: "ACME_TRACKER_TOKEN",
	}
}

func TestWriteTracker_CustomNames(t *testing.T) {
	t.Parallel()

	const own = `{"type":"http","url":"${ACME_TRACKER_URL}/mcp",` +
		`"headers":{"Authorization":"Bearer ${ACME_TRACKER_TOKEN}"}}`
	testCases := []struct {
		name      string
		seed      string
		wantAdded bool
		wantEntry string
	}{
		{name: "fresh file", wantAdded: true, wantEntry: own},
		{
			name:      "a user entry under the custom name is left alone",
			seed:      `{"mcpServers":{"acme-tracker":{"type":"http","url":"https://own.example.test/mcp"}}}`,
			wantEntry: `{"type":"http","url":"https://own.example.test/mcp"}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			if testCase.seed != "" {
				if err := os.WriteFile(
					filepath.Join(repoDir, ".mcp.json"), []byte(testCase.seed), 0o600,
				); err != nil {
					t.Fatal(err)
				}
			}
			added, err := WriteTracker(repoDir, customNames(), gitignore.ModeGitignore)
			if err != nil {
				t.Fatalf("WriteTracker: %v", err)
			}
			if added != testCase.wantAdded {
				t.Errorf("added = %v, want %v", added, testCase.wantAdded)
			}
			servers := readTrackerFile(t, repoDir)
			var compact bytes.Buffer
			if err = json.Compact(&compact, servers["acme-tracker"]); err != nil {
				t.Fatal(err)
			}
			if compact.String() != testCase.wantEntry {
				t.Errorf("entry = %s, want %s", compact.String(), testCase.wantEntry)
			}
			if _, stray := servers["tracker"]; stray {
				t.Error("an entry was written under the default name")
			}
		})
	}
}

func TestUnsetTrackerEnv_CustomNames(t *testing.T) {
	t.Setenv("ACME_TRACKER_URL", "")
	t.Setenv("ACME_TRACKER_TOKEN", "x")
	t.Setenv("TRACKER_URL", "set")
	want := []string{"ACME_TRACKER_URL"}
	if got := UnsetTrackerEnv(customNames()); !slices.Equal(got, want) {
		t.Errorf("UnsetTrackerEnv() = %v, want %v", got, want)
	}
}

func TestWriteTracker_RenameDropsEarlierOwnEntry(t *testing.T) {
	t.Parallel()

	const first = `"acme-tracker":{"type":"http","url":"${ACME_TRACKER_URL}/mcp",` +
		`"headers":{"Authorization":"Bearer ${ACME_TRACKER_TOKEN}"}}`
	const theirs = `"acme-own":{"type":"http","url":"https://own.example.test/mcp",` +
		`"headers":{"Authorization":"Bearer ${ACME_TRACKER_TOKEN}"}}`
	testCases := []struct {
		name     string
		seed     string
		wantKeys []string
	}{
		{
			name:     "an earlier own entry under another name is dropped",
			seed:     `{"mcpServers":{` + first + `}}`,
			wantKeys: []string{"acme-two"},
		},
		{
			name:     "a user entry of another shape stays",
			seed:     `{"mcpServers":{` + first + `,` + theirs + `}}`,
			wantKeys: []string{"acme-own", "acme-two"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			if err := os.WriteFile(
				filepath.Join(repoDir, ".mcp.json"), []byte(testCase.seed), 0o600,
			); err != nil {
				t.Fatal(err)
			}
			names := trackername.Names{Server: "acme-two"}
			if _, err := WriteTracker(repoDir, names, gitignore.ModeGitignore); err != nil {
				t.Fatalf("WriteTracker: %v", err)
			}
			got := slices.Sorted(maps.Keys(readTrackerFile(t, repoDir)))
			if !slices.Equal(got, testCase.wantKeys) {
				t.Errorf("servers = %v, want %v", got, testCase.wantKeys)
			}
		})
	}
}

func TestRemove_OwnShapeUnderAnyKey(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		entry    string
		wantGone bool
	}{
		{
			name: "own shape with custom env names",
			entry: `{"type":"http","url":"${ACME_TRACKER_URL}/mcp",` +
				`"headers":{"Authorization":"Bearer ${ACME_TRACKER_TOKEN}"}}`,
			wantGone: true,
		},
		{
			name: "an extra header makes it the user's",
			entry: `{"type":"http","url":"${ACME_URL}/mcp","headers":` +
				`{"Authorization":"Bearer ${ACME_TOKEN}","X-Acme":"1"}}`,
		},
		{
			name: "a literal url makes it the user's",
			entry: `{"type":"http","url":"https://own.example.test/mcp",` +
				`"headers":{"Authorization":"Bearer ${ACME_TOKEN}"}}`,
		},
		{
			name: "a literal token makes it the user's",
			entry: `{"type":"http","url":"${ACME_URL}/mcp",` +
				`"headers":{"Authorization":"Bearer secret"}}`,
		},
		{
			name: "another transport type makes it the user's",
			entry: `{"type":"sse","url":"${ACME_URL}/mcp",` +
				`"headers":{"Authorization":"Bearer ${ACME_TOKEN}"}}`,
		},
		{
			name: "an invalid env name makes it the user's",
			entry: `{"type":"http","url":"${A B}/mcp",` +
				`"headers":{"Authorization":"Bearer ${ACME_TOKEN}"}}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			seed := `{"mcpServers":{"acme-two":` + testCase.entry + `}}`
			if err := os.WriteFile(
				filepath.Join(repoDir, ".mcp.json"), []byte(seed), 0o600,
			); err != nil {
				t.Fatal(err)
			}
			if _, err := Remove(repoDir); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			raw, err := os.ReadFile(filepath.Join(repoDir, ".mcp.json"))
			gone := err != nil || !bytes.Contains(raw, []byte("acme-two"))
			if gone != testCase.wantGone {
				t.Errorf("entry gone = %v, want %v", gone, testCase.wantGone)
			}
		})
	}
}
