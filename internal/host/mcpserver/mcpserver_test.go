package mcpserver

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestManagedNames(t *testing.T) {
	t.Parallel()

	got := ManagedNames()
	want := []string{"agent-lsp", "dart", "gopls", "svelte"}
	if !slices.Equal(got, want) {
		t.Errorf("ManagedNames = %v, want %v", got, want)
	}
}

func serverNames(servers []Server) []string {
	names := make([]string, 0, len(servers))
	for _, srv := range servers {
		names = append(names, srv.Name)
	}
	return names
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_DedicatedServers(t *testing.T) {
	testCases := []struct {
		name        string
		onPath      map[string]string
		languages   []language.ID
		wantWired   []string
		wantSkipped []string
	}{
		{
			name: "go with gopls", onPath: map[string]string{"gopls": bareStub},
			languages: []language.ID{language.Go}, wantWired: []string{"gopls"},
		},
		{
			name: "dart missing is skipped", onPath: map[string]string{"gopls": bareStub},
			languages: []language.ID{language.Go, language.Dart},
			wantWired: []string{"gopls"}, wantSkipped: []string{"dart"},
		},
		{
			name:      "both in the order given",
			onPath:    map[string]string{"gopls": bareStub, "dart": bareStub},
			languages: []language.ID{language.Dart, language.Go},
			wantWired: []string{"dart", "gopls"},
		},
		{
			name: "a language outside the table", onPath: map[string]string{"gopls": bareStub},
			languages: []language.ID{language.ID("acme")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, testCase.onPath)
			plan := Resolve(testCase.languages, nil)
			if got := serverNames(plan.Servers); !slices.Equal(got, testCase.wantWired) {
				t.Errorf("wired = %v, want %v", got, testCase.wantWired)
			}
			if !slices.Equal(plan.Skipped, testCase.wantSkipped) {
				t.Errorf("skipped = %v, want %v", plan.Skipped, testCase.wantSkipped)
			}
		})
	}
}

func TestIsManaged(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		server  string
		command string
		want    bool
	}{
		{name: "gopls running gopls", server: "gopls", command: "gopls", want: true},
		{name: "dart running dart", server: "dart", command: "dart", want: true},
		{
			name:    "agent-lsp running agent-lsp",
			server:  "agent-lsp",
			command: "agent-lsp",
			want:    true,
		},
		{name: "svelte running svelte-mcp", server: "svelte", command: "svelte-mcp", want: true},
		{name: "our name, another command", server: "gopls", command: "my-gopls"},
		{name: "another name, our command", server: "mine", command: "gopls"},
		{name: "empty", server: "", command: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsManaged(testCase.server, testCase.command); got != testCase.want {
				t.Errorf("IsManaged(%q, %q) = %v, want %v",
					testCase.server, testCase.command, got, testCase.want)
			}
		})
	}
}

func TestServerFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		lang        language.ID
		wantCommand string
		wantFound   bool
	}{
		{"go", language.Go, "gopls", true},
		{"dart", language.Dart, "dart", true},
		{"python goes to agent-lsp", language.Python, "agent-lsp", true},
		{"svelte goes to agent-lsp", language.Svelte, "agent-lsp", true},
		{"a language with no server", language.ID("acme"), "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, found := ServerFor(testCase.lang)

			if found != testCase.wantFound || got.Command != testCase.wantCommand {
				t.Errorf("ServerFor = %+v, %v; want command %q, %v",
					got, found, testCase.wantCommand, testCase.wantFound)
			}
		})
	}
}
