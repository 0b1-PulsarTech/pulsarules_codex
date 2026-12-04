package mcp

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_FreshFile(t *testing.T) {
	fakeOnPath(t, "gopls")
	repoDir := t.TempDir()

	wired, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if want := []string{"gopls"}; !slices.Equal(wired, want) {
		t.Errorf("wired = %v, want %v", wired, want)
	}
	gopls := readServer(t, repoDir, "gopls")
	if gopls.Command != "gopls" {
		t.Errorf("command = %q, want gopls", gopls.Command)
	}
	if gopls.Cwd != repoDir {
		t.Errorf("cwd = %q, want %q", gopls.Cwd, repoDir)
	}
}

func TestRenderServers_EscapesRepoDir(t *testing.T) {
	t.Parallel()

	servers := []mcpserver.Server{{Name: "gopls", Command: "gopls", Args: []string{"mcp"}}}
	testCases := []struct {
		name    string
		repoDir string
	}{
		{name: "plain path", repoDir: "/home/dev/p"},
		{name: "windows backslashes", repoDir: `C:\Users\dev\p`},
		{name: "embedded quote", repoDir: `a"b`},
		{name: "html characters", repoDir: "a<b>&c"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rendered, err := renderServers(testCase.repoDir, servers)
			if err != nil {
				t.Fatalf("renderServers: %v", err)
			}
			var got mcpServer
			if err = json.Unmarshal(rendered["gopls"], &got); err != nil {
				t.Fatalf("rendered entry is not valid JSON: %v", err)
			}
			if got.Cwd != testCase.repoDir {
				t.Errorf("cwd = %q, want %q", got.Cwd, testCase.repoDir)
			}
			if got.Command != "gopls" || !slices.Equal(got.Args, []string{"mcp"}) {
				t.Errorf("entry = %+v, want gopls mcp", got)
			}
		})
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_PreservesExisting(t *testing.T) {
	fakeOnPath(t, "gopls")
	repoDir := t.TempDir()
	seed := `{
  "someTopLevel": {"keep": true},
  "mcpServers": {
    "other": {"command": "other-mcp", "args": ["serve"], "cwd": "/x"}
  }
}`
	path := filepath.Join(repoDir, ".mcp.json")
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if _, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore); err != nil {
		t.Fatalf("Write #1: %v", err)
	}
	if _, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore); err != nil {
		t.Fatalf("Write #2: %v", err)
	}

	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var config struct {
		SomeTopLevel json.RawMessage            `json:"someTopLevel"`
		MCPServers   map[string]json.RawMessage `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(config.SomeTopLevel) == 0 {
		t.Error("lost unrelated top-level key someTopLevel")
	}
	for _, name := range []string{"other", "gopls"} {
		if _, ok := config.MCPServers[name]; !ok {
			t.Errorf("missing server %q", name)
		}
	}
	if len(config.MCPServers) != 2 {
		t.Errorf("server count = %d, want 2 (no duplication)", len(config.MCPServers))
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_GitignoresMCPJSON(t *testing.T) {
	fakeOnPath(t, "gopls")
	repoDir := t.TempDir()

	if _, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore); err != nil {
		t.Fatalf("Write: %v", err)
	}
	giContent, err := os.ReadFile(filepath.Join(repoDir, ".gitignore")) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if !strings.Contains(string(giContent), ".mcp.json") {
		t.Errorf(".gitignore missing .mcp.json entry, got %q", giContent)
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_LanguageAware(t *testing.T) {
	fakeOnPath(t, "gopls", "dart")

	testCases := []struct {
		name      string
		languages []language.ID
		want      []string
	}{
		{
			name:      "dart only wires dart, not gopls",
			languages: []language.ID{language.Dart},
			want:      []string{"dart"},
		},
		{
			name:      "a language with no managed server wires nothing",
			languages: []language.ID{language.ID("acme")},
		},
		{
			name:      "go+dart wires both",
			languages: []language.ID{language.Go, language.Dart},
			want:      []string{"dart", "gopls"},
		},
	}
	//nolint:paralleltest // shares the outer fakeOnPath PATH stub; not parallel-safe.
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repoDir := t.TempDir()
			servers := mcpserver.Resolve(testCase.languages, nil).Servers
			wired, _, err := Write(repoDir, servers, gitignore.ModeGitignore)
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			got := slices.Clone(wired)
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("wired = %v, want %v", got, testCase.want)
			}
			if len(testCase.want) == 0 {
				if _, statErr := os.Stat(filepath.Join(repoDir, ".mcp.json")); statErr == nil {
					t.Error("expected no .mcp.json to be written when nothing was wired")
				}
			}
		})
	}
}

func TestWrite_SkipsMissingCommand(t *testing.T) {
	t.Setenv("PATH", "")
	repoDir := t.TempDir()

	plan := mcpserver.Resolve([]language.ID{language.Go}, nil)
	wired, _, err := Write(repoDir, plan.Servers, gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(wired) != 0 {
		t.Errorf("wired = %v, want none", wired)
	}
	if want := []string{"gopls"}; !slices.Equal(plan.Skipped, want) {
		t.Errorf("skipped = %v, want %v", plan.Skipped, want)
	}
	if _, statErr := os.Stat(filepath.Join(repoDir, ".mcp.json")); statErr == nil {
		t.Error("expected no .mcp.json to be written when everything was skipped")
	}
}

func goServers() []mcpserver.Server {
	return mcpserver.Resolve([]language.ID{language.Go}, nil).Servers
}

type mcpServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Cwd     string   `json:"cwd"`
}

func readServer(tb testing.TB, repoDir, name string) mcpServer {
	tb.Helper()
	raw, err := os.ReadFile(filepath.Join(repoDir, ".mcp.json")) //nolint:gosec // temp dir.
	if err != nil {
		tb.Fatalf("read .mcp.json: %v", err)
	}
	var config struct {
		MCPServers map[string]mcpServer `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		tb.Fatalf("parse .mcp.json: %v", err)
	}
	server, ok := config.MCPServers[name]
	if !ok {
		tb.Fatalf("missing server %q in %+v", name, config.MCPServers)
	}
	return server
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_ParseFailureWording(t *testing.T) {
	fakeOnPath(t, "gopls")

	testCases := []struct {
		name string
		seed string
		want string
	}{
		{
			name: "file not an object", seed: `[1]`,
			want: "merge servers: parse existing .mcp.json: " +
				"json: cannot unmarshal array into Go value of type map[string]jsontext.Value",
		},
		{
			name: "mcpServers of the wrong type", seed: `{"mcpServers":"x"}`,
			want: "merge servers: parse existing mcpServers: " +
				"json: cannot unmarshal string into Go value of type map[string]jsontext.Value",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repoDir := t.TempDir()
			path := filepath.Join(repoDir, ".mcp.json")
			if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
				t.Fatalf("seed: %v", err)
			}
			_, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore)
			if !errors.Is(err, jsondoc.ErrUnparseable) || err.Error() != testCase.want {
				t.Fatalf("err = %v, want ErrUnparseable with text %q", err, testCase.want)
			}
		})
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_NullInputIsWired(t *testing.T) {
	fakeOnPath(t, "gopls")

	for _, seed := range []string{`null`, `{"mcpServers":null}`} {
		t.Run(seed, func(t *testing.T) {
			repoDir := t.TempDir()
			if err := os.WriteFile(
				filepath.Join(repoDir, ".mcp.json"), []byte(seed), 0o600,
			); err != nil {
				t.Fatalf("seed: %v", err)
			}
			if _, _, err := Write(repoDir, goServers(), gitignore.ModeGitignore); err != nil {
				t.Fatalf("Write(%s): %v", seed, err)
			}
			if got := readServer(t, repoDir, "gopls"); got.Command != "gopls" {
				t.Errorf("gopls command = %q, want gopls", got.Command)
			}
		})
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWrite_ExcludeModeLeavesTrackedIgnoreAlone(t *testing.T) {
	fakeOnPath(t, "gopls")
	repoDir := t.TempDir()
	const owned = "# Installed by pulsarules_cli\n.mcp.json\n"
	seed := filepath.Join(repoDir, ".gitignore")
	if err := os.WriteFile(seed, []byte("keep\n"+owned), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Write(repoDir, goServers(), gitignore.ModeExclude); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := os.ReadFile(seed) //nolint:gosec // temp dir.
	if err != nil || string(got) != "keep\n" {
		t.Errorf(".gitignore = %q (%v), want user line only", got, err)
	}
}

func TestWrite_EnvAndAlwaysLoad(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	servers := []mcpserver.Server{
		{
			Name: "gopls", Command: "gopls", Args: []string{"mcp"}, AlwaysLoad: true,
			Env: map[string]string{"GOWORK": "/work/acme/go.work"},
		},
		{Name: "dart", Command: "dart", Args: []string{"mcp-server"}},
	}
	if _, _, err := Write(repoDir, servers, gitignore.ModeGitignore); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(repoDir, ".mcp.json")) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read .mcp.json: %v", err)
	}
	var config struct {
		MCPServers map[string]struct {
			AlwaysLoad *bool             `json:"alwaysLoad"`
			Env        map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("parse .mcp.json: %v", err)
	}
	gopls, dart := config.MCPServers["gopls"], config.MCPServers["dart"]
	if gopls.AlwaysLoad == nil || !*gopls.AlwaysLoad {
		t.Errorf("gopls alwaysLoad = %v, want true", gopls.AlwaysLoad)
	}
	if got := gopls.Env["GOWORK"]; got != "/work/acme/go.work" {
		t.Errorf("gopls env GOWORK = %q, want /work/acme/go.work", got)
	}
	if dart.AlwaysLoad != nil || dart.Env != nil {
		t.Errorf("dart carries alwaysLoad %v / env %v, want neither", dart.AlwaysLoad, dart.Env)
	}
}
