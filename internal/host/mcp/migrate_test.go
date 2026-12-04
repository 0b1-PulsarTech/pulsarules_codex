package mcp

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcporigin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func ownedEntry(repoDir string) string {
	return `"gopls": {"command": "gopls", "args": ["mcp"], "cwd": "` + repoDir + `"}`
}

func TestInventory(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	body := `{"mcpServers": {` + ownedEntry(repoDir) + `,
		"dart": {"command": "my-dart", "args": []}, "other": {"command": "x"}}}`
	if err := os.WriteFile(filepath.Join(repoDir, ".mcp.json"), []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	ours, foreign, err := Inventory(repoDir)
	if err != nil {
		t.Fatalf("Inventory: %v", err)
	}
	if !slices.Equal(ours, []string{"gopls"}) || !slices.Equal(foreign, []string{"dart"}) {
		t.Errorf("ours = %v, foreign = %v; want [gopls] and [dart]", ours, foreign)
	}
}

func TestMigrate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		body      func(repoDir string) string
		names     []string
		wantMoved []string
		wantFile  bool
		wantKeys  []string
	}{
		{
			"only our entries leaves no file",
			func(dir string) string { return `{"mcpServers": {` + ownedEntry(dir) + `}}` },
			[]string{"gopls"},
			[]string{"gopls"},
			false, nil,
		},
		{
			"a user server keeps the file",
			func(dir string) string {
				return `{"mcpServers": {` + ownedEntry(dir) + `, "other": {"command": "x"}}}`
			},
			[]string{"gopls"},
			[]string{"gopls"},
			true,
			[]string{"other"},
		},
		{
			"an entry outside the list stays",
			func(dir string) string { return `{"mcpServers": {` + ownedEntry(dir) + `}}` },
			[]string{"dart"},
			nil, true,
			[]string{"gopls"},
		},
		{
			"a user server under our name stays",
			func(string) string {
				return `{"mcpServers": {"gopls": {"command": "mine", "cwd": "/x"}}}`
			},
			[]string{"gopls"},
			nil, true,
			[]string{"gopls"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repoDir := t.TempDir()
			path := filepath.Join(repoDir, ".mcp.json")
			if err := os.WriteFile(path, []byte(testCase.body(repoDir)), 0o600); err != nil {
				t.Fatalf("seed: %v", err)
			}

			moved, err := Migrate(repoDir, testCase.names)
			if err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			if !slices.Equal(moved, testCase.wantMoved) {
				t.Errorf("moved = %v, want %v", moved, testCase.wantMoved)
			}
			_, statErr := os.Stat(path)
			if (statErr == nil) != testCase.wantFile {
				t.Fatalf("file kept = %v, want %v", statErr == nil, testCase.wantFile)
			}
			if testCase.wantFile && !hasOnlyServers(t, path, testCase.wantKeys) {
				t.Errorf("servers after Migrate differ from %v", testCase.wantKeys)
			}
		})
	}
}

func hasOnlyServers(t *testing.T, path string, want []string) bool {
	t.Helper()
	doc, err := jsondoc.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	servers, err := jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		t.Fatalf("section: %v", err)
	}
	return slices.Equal(slices.Sorted(maps.Keys(servers)), want)
}

func TestRemove_RestoresAfterMigrateKeepsUserFile(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	body := `{"mcpServers": {` + ownedEntry(repoDir) + `, "other": {"command": "x"}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := Migrate(repoDir, []string{"gopls"}); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore); err != nil {
		t.Fatalf("WriteTracker: %v", err)
	}

	if _, err := Remove(repoDir); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if !hasOnlyServers(t, path, []string{"other"}) {
		t.Errorf("the user's server did not survive the round trip")
	}
	if _, err := os.Stat(OriginPath(repoDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("origin record left behind, stat err = %v", err)
	}
}

func TestWriteTracker_RecordsOrigin(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	if _, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore); err != nil {
		t.Fatalf("WriteTracker: %v", err)
	}

	recorded, found := mcporigin.Read(OriginPath(repoDir))

	if !found || !recorded.Created {
		t.Fatalf("origin = %+v, found %v; want Created", recorded, found)
	}
	if _, err := Remove(repoDir); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file we created was left behind, stat err = %v", err)
	}
}

func TestRemove_SettlesAMigrationWithNoManagedEntryLeft(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	body := `{"mcpServers": {` + ownedEntry(repoDir) + `, "other": {"command": "x"}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := Migrate(repoDir, []string{"gopls"}); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	changed, err := Remove(repoDir)
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if _, statErr := os.Stat(OriginPath(repoDir)); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("origin record left behind, stat err = %v, changed = %v", statErr, changed)
	}
	if !hasOnlyServers(t, path, []string{"other"}) {
		t.Error("the user's server did not survive")
	}
}

func TestRemove_KeepsAFileWeCreatedOnceTheUserAddedAServer(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	if _, err := WriteTracker(repoDir, trackername.Names{}, gitignore.ModeGitignore); err != nil {
		t.Fatalf("WriteTracker: %v", err)
	}
	doc, err := jsondoc.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	servers, err := jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		t.Fatalf("section: %v", err)
	}
	servers["mine"] = json.RawMessage(`{"command": "x"}`)
	if err = saveServers(doc, servers, path); err != nil {
		t.Fatalf("save: %v", err)
	}

	if _, err = Remove(repoDir); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if !hasOnlyServers(t, path, []string{"mine"}) {
		t.Error("a file holding the user's server was deleted or altered")
	}
}

func TestRemove_DropsTheExcludeLineAfterAMigration(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	vcstest.Init(t, repoDir)
	path := filepath.Join(repoDir, ".mcp.json")
	body := `{"mcpServers": {` + ownedEntry(repoDir) + `, "other": {"command": "x"}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := gitignore.ModeExclude.Ensure(repoDir, ".mcp.json"); err != nil {
		t.Fatalf("exclude: %v", err)
	}
	if _, err := Migrate(repoDir, []string{"gopls"}); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if _, err := Remove(repoDir); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(repoDir, ".git", "info", "exclude"))
	if err != nil {
		t.Fatalf("read exclude: %v", err)
	}
	if strings.Contains(string(raw), ".mcp.json") {
		t.Errorf("exclude still lists .mcp.json:\n%s", raw)
	}
}
