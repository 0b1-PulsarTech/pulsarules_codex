package mcpserver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func versionsFile(tb testing.TB, content string) {
	tb.Helper()
	dataHome := tb.TempDir()
	tb.Setenv("XDG_DATA_HOME", dataHome)
	if content == "" {
		return
	}
	dir := filepath.Join(dataHome, "svelte-tools")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		tb.Fatalf("mkdir %q: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "VERSIONS"), []byte(content), 0o600); err != nil {
		tb.Fatalf("write VERSIONS: %v", err)
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_Svelte(t *testing.T) {
	const currentVersions = "# pinned\nimage=localhost/svelte-tools:1\n" +
		"@sveltejs/mcp=0.1.31\nsvelte-language-server=0.18.8\nsvelte-check=4.7.9\n"
	both := map[string]string{"agent-lsp": bareStub, "svelte-ls": bareStub, "svelte-mcp": bareStub}
	testCases := []struct {
		name         string
		onPath       map[string]string
		versions     string
		settings     Settings
		wantWired    []string
		wantArgs     []string
		wantSkipped  []string
		wantFindings []string
		wantWarnings int
	}{
		{
			name: "the language server and the docs server", onPath: both,
			versions: currentVersions, wantWired: []string{"agent-lsp", "svelte"},
			wantArgs:     []string{"svelte:svelte-ls,--stdio"},
			wantFindings: []string{"agent-lsp:mismatch"},
		},
		{
			name: "the bun variant", onPath: map[string]string{
				"agent-lsp": bareStub, "svelte-ls-bun": bareStub, "svelte-mcp": bareStub,
			},
			versions: currentVersions, settings: Settings{"svelte": {Runtime: "bun"}},
			wantWired:    []string{"agent-lsp", "svelte"},
			wantArgs:     []string{"svelte:svelte-ls-bun,--stdio"},
			wantFindings: []string{"agent-lsp:mismatch"},
		},
		{
			name: "an unknown runtime falls back to node and warns", onPath: both,
			versions: currentVersions, settings: Settings{"svelte": {Runtime: "deno"}},
			wantWired:    []string{"agent-lsp", "svelte"},
			wantArgs:     []string{"svelte:svelte-ls,--stdio"},
			wantFindings: []string{"agent-lsp:mismatch"}, wantWarnings: 1,
		},
		{
			name: "no docs server on PATH", versions: currentVersions,
			onPath:    map[string]string{"agent-lsp": bareStub, "svelte-ls": bareStub},
			wantWired: []string{"agent-lsp"}, wantArgs: []string{"svelte:svelte-ls,--stdio"},
			wantSkipped: []string{"svelte"}, wantFindings: []string{"agent-lsp:mismatch"},
		},
		{
			name: "no language server on PATH", versions: currentVersions,
			onPath:       map[string]string{"agent-lsp": bareStub, "svelte-mcp": bareStub},
			wantWired:    []string{"svelte"},
			wantFindings: []string{"agent-lsp:mismatch", "svelte-ls:missing"},
		},
		{
			name: "the docs server can be switched off", onPath: both, versions: currentVersions,
			settings:  Settings{"svelte": {Disabled: true}},
			wantWired: []string{"agent-lsp"}, wantArgs: []string{"svelte:svelte-ls,--stdio"},
			wantFindings: []string{"agent-lsp:mismatch"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, testCase.onPath)
			versionsFile(t, testCase.versions)
			plan := Resolve([]language.ID{language.Svelte}, testCase.settings)
			if got := serverNames(plan.Servers); !slices.Equal(got, testCase.wantWired) {
				t.Fatalf("wired = %v, want %v", got, testCase.wantWired)
			}
			if len(testCase.wantArgs) > 0 &&
				!slices.Equal(plan.Servers[0].Args, testCase.wantArgs) {
				t.Errorf("args = %v, want %v", plan.Servers[0].Args, testCase.wantArgs)
			}
			if !slices.Equal(plan.Skipped, testCase.wantSkipped) {
				t.Errorf("skipped = %v, want %v", plan.Skipped, testCase.wantSkipped)
			}
			if got := findingKeys(plan.Findings); !slices.Equal(got, testCase.wantFindings) {
				t.Errorf("findings = %v, want %v", got, testCase.wantFindings)
			}
			if len(plan.Warnings) != testCase.wantWarnings {
				t.Errorf("warnings = %v, want %d", plan.Warnings, testCase.wantWarnings)
			}
		})
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_SvelteDocsServerFollowsAlwaysLoad(t *testing.T) {
	testCases := []struct {
		name     string
		settings Settings
		want     bool
	}{
		{"loads at session open", nil, true},
		{"the setting turns it off", Settings{"svelte": {AlwaysLoad: new(false)}}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, map[string]string{"svelte-mcp": bareStub})
			versionsFile(t, "")
			plan := Resolve([]language.ID{language.Svelte}, testCase.settings)
			if len(plan.Servers) != 1 || plan.Servers[0].AlwaysLoad != testCase.want {
				t.Errorf("servers = %+v, want AlwaysLoad %v", plan.Servers, testCase.want)
			}
			if len(plan.Servers) == 1 && len(plan.Servers[0].Args) != 0 {
				t.Errorf("svelte-mcp args = %v, want none", plan.Servers[0].Args)
			}
		})
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_SvelteDocsServerNeedsSvelte(t *testing.T) {
	scriptsOnPath(t, map[string]string{"svelte-mcp": bareStub})
	versionsFile(t, "")
	if plan := Resolve([]language.ID{language.Python}, nil); len(plan.Servers) != 0 {
		t.Errorf("servers = %v, want none without svelte", serverNames(plan.Servers))
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_SvelteVersionDrift(t *testing.T) {
	testCases := []struct {
		name         string
		versions     string
		wantFindings []string
	}{
		{
			name:     "drifted pins warn",
			versions: "@sveltejs/mcp=0.1.30\nsvelte-language-server=0.18.9\n",
			wantFindings: []string{
				"agent-lsp:mismatch",
				"svelte-ls:mismatch",
				"svelte-mcp:mismatch",
			},
		},
		{
			name:         "one drifted pin warns once",
			versions:     "# note\n@sveltejs/mcp=0.1.31\nsvelte-language-server=0.18.9\n",
			wantFindings: []string{"agent-lsp:mismatch", "svelte-ls:mismatch"},
		},
		{
			name:         "no VERSIONS file means nothing to compare",
			wantFindings: []string{"agent-lsp:mismatch"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, map[string]string{
				"agent-lsp": bareStub, "svelte-ls": bareStub, "svelte-mcp": bareStub,
			})
			versionsFile(t, testCase.versions)
			plan := Resolve([]language.ID{language.Svelte}, nil)
			if got := findingKeys(plan.Findings); !slices.Equal(got, testCase.wantFindings) {
				t.Errorf("findings = %v, want %v", got, testCase.wantFindings)
			}
		})
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_SvelteImageDrift(t *testing.T) {
	const versions = "image=localhost/svelte-tools:1\nimage_id=aaa111\n"
	testCases := []struct {
		name        string
		onPath      map[string]string
		languages   []language.ID
		versions    string
		wantWarning bool
	}{
		{
			name:        "the image id differs from the recorded one",
			onPath:      map[string]string{"podman": "echo bbb222"},
			languages:   []language.ID{language.Svelte},
			versions:    versions,
			wantWarning: true,
		},
		{
			name:      "the image id matches",
			onPath:    map[string]string{"podman": "echo aaa111"},
			languages: []language.ID{language.Svelte},
			versions:  versions,
		},
		{
			name:      "podman is absent",
			onPath:    map[string]string{},
			languages: []language.ID{language.Svelte},
			versions:  versions,
		},
		{
			name:      "the VERSIONS file records no image id",
			onPath:    map[string]string{"podman": "echo bbb222"},
			languages: []language.ID{language.Svelte},
			versions:  "image=localhost/svelte-tools:1\n",
		},
		{
			name:      "the project has no svelte",
			onPath:    map[string]string{"podman": "echo bbb222"},
			languages: []language.ID{language.Go},
			versions:  versions,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, testCase.onPath)
			versionsFile(t, testCase.versions)
			plan := Resolve(testCase.languages, nil)
			got := slices.ContainsFunc(plan.Warnings, func(warning string) bool {
				return strings.Contains(warning, "image_id")
			})
			if got != testCase.wantWarning {
				t.Errorf(
					"image drift warned = %v, want %v: %q",
					got,
					testCase.wantWarning,
					plan.Warnings,
				)
			}
		})
	}
}
