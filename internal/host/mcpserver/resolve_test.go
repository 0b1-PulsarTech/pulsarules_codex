package mcpserver

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func scriptsOnPath(tb testing.TB, scripts map[string]string) {
	tb.Helper()
	dir := tb.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700,
		); err != nil {
			tb.Fatalf("write fake %q on PATH: %v", name, err)
		}
	}
	tb.Setenv("PATH", dir)
}

func findingKeys(findings []Finding) []string {
	keys := make([]string, 0, len(findings))
	for _, finding := range findings {
		keys = append(keys, finding.Name+":"+string(finding.Status))
	}
	slices.Sort(keys)
	return keys
}

const (
	tyCurrent = "echo ty 0.0.84"
	bareStub  = ":"
)

type agentCase struct {
	name         string
	onPath       map[string]string
	languages    []language.ID
	settings     Settings
	wantWired    []string
	wantArgs     []string
	wantSkipped  []string
	wantFindings []string
}

func runAgentCases(t *testing.T, testCases []agentCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, testCase.onPath)
			plan := Resolve(testCase.languages, testCase.settings)
			if got := serverNames(plan.Servers); !slices.Equal(got, testCase.wantWired) {
				t.Fatalf("wired = %v, want %v", got, testCase.wantWired)
			}
			if len(plan.Servers) > 0 && !slices.Equal(plan.Servers[0].Args, testCase.wantArgs) {
				t.Errorf("args = %v, want %v", plan.Servers[0].Args, testCase.wantArgs)
			}
			if !slices.Equal(plan.Skipped, testCase.wantSkipped) {
				t.Errorf("skipped = %v, want %v", plan.Skipped, testCase.wantSkipped)
			}
			if got := findingKeys(plan.Findings); !slices.Equal(got, testCase.wantFindings) {
				t.Errorf("findings = %v, want %v", got, testCase.wantFindings)
			}
		})
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_AgentLSPWiresTheBackingServers(t *testing.T) {
	allThree := map[string]string{
		"agent-lsp": bareStub,
		"ty":        tyCurrent,
		"tsgo":      bareStub,
	}
	runAgentCases(t, []agentCase{
		{
			name:      "python and typescript share one agent-lsp",
			onPath:    allThree,
			languages: []language.ID{language.Python, language.TypeScript},
			wantWired: []string{"agent-lsp"},
			wantArgs: []string{
				"python:ty,server",
				"typescript:tsgo,--lsp,--stdio",
			},
			wantFindings: []string{"agent-lsp:mismatch", "tsgo:mismatch"},
		},
		{
			name:         "a missing backing server is reported and left out",
			onPath:       map[string]string{"agent-lsp": bareStub, "ty": tyCurrent},
			languages:    []language.ID{language.Python, language.TypeScript},
			wantWired:    []string{"agent-lsp"},
			wantArgs:     []string{"python:ty,server"},
			wantFindings: []string{"agent-lsp:mismatch", "tsgo:missing"},
		},
		{
			name:         "an old ty still wires but warns",
			onPath:       map[string]string{"agent-lsp": bareStub, "ty": "echo ty 0.0.67"},
			languages:    []language.ID{language.Python},
			wantWired:    []string{"agent-lsp"},
			wantArgs:     []string{"python:ty,server"},
			wantFindings: []string{"agent-lsp:mismatch", "ty:mismatch"},
		},
		{
			name: "ty version with trailing build metadata is the current pin",
			onPath: map[string]string{
				"agent-lsp": bareStub, "ty": `echo "ty 0.0.84 (abc1234 2026-01-02)"`,
			},
			languages:    []language.ID{language.Python},
			wantWired:    []string{"agent-lsp"},
			wantArgs:     []string{"python:ty,server"},
			wantFindings: []string{"agent-lsp:mismatch"},
		},
		{
			name:         "settings restrict the languages",
			onPath:       allThree,
			languages:    []language.ID{language.Python, language.TypeScript},
			settings:     Settings{"agent-lsp": {Languages: []language.ID{language.Python}}},
			wantWired:    []string{"agent-lsp"},
			wantArgs:     []string{"python:ty,server"},
			wantFindings: []string{"agent-lsp:mismatch"},
		},
	})
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_AgentLSPStaysOut(t *testing.T) {
	runAgentCases(t, []agentCase{
		{
			name:         "no backing server leaves agent-lsp unwired",
			onPath:       map[string]string{"agent-lsp": bareStub},
			languages:    []language.ID{language.Python, language.Rust},
			wantFindings: []string{"agent-lsp:mismatch", "rust-analyzer:missing", "ty:missing"},
		},
		{
			name:        "agent-lsp missing is skipped",
			onPath:      map[string]string{"ty": tyCurrent},
			languages:   []language.ID{language.Python},
			wantSkipped: []string{"agent-lsp"},
		},
		{
			name:      "settings can switch a server off",
			onPath:    map[string]string{"agent-lsp": bareStub, "ty": tyCurrent},
			languages: []language.ID{language.Python},
			settings:  Settings{"agent-lsp": {Disabled: true}},
		},
	})
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_AlwaysLoadFollowsTheSetting(t *testing.T) {
	testCases := []struct {
		name     string
		settings Settings
		want     bool
	}{
		{"steered servers load at session open", nil, true},
		{"the setting turns it off", Settings{"gopls": {AlwaysLoad: new(false)}}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scriptsOnPath(t, map[string]string{"gopls": bareStub})
			plan := Resolve([]language.ID{language.Go}, testCase.settings)
			if len(plan.Servers) != 1 || plan.Servers[0].AlwaysLoad != testCase.want {
				t.Errorf("servers = %+v, want AlwaysLoad %v", plan.Servers, testCase.want)
			}
		})
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestBackingArgs_SkipsABackingBelowItsFloor(t *testing.T) {
	scriptsOnPath(t, map[string]string{"oldls": "echo oldls 1.0.0", "newls": "echo newls 2.0.0"})
	pick := func(id language.ID) Backing {
		binary := "newls"
		if id == language.Python {
			binary = "oldls"
		}
		return Backing{
			Pin:  Pinned{Binary: binary, Version: "2.0.0", Floor: "1.5.0", Probe: ProbeVersionFlag},
			Args: []string{"--stdio"},
		}
	}
	languages := []language.ID{language.Python, language.Svelte}
	args, served, findings := backingArgs(languages, pick, nil)
	if want := []string{"svelte:newls,--stdio"}; !slices.Equal(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}
	if want := []language.ID{language.Svelte}; !slices.Equal(served, want) {
		t.Errorf("served = %v, want %v", served, want)
	}
	if got, want := findingKeys(findings), []string{"oldls:below-floor"}; !slices.Equal(got, want) {
		t.Errorf("findings = %v, want %v", got, want)
	}
	for _, finding := range findings {
		if finding.Name == "oldls" && !slices.Equal(finding.Languages, []string{"Python"}) {
			t.Errorf("oldls languages = %v, want [Python]", finding.Languages)
		}
	}
}
