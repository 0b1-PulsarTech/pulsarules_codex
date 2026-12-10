package install

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/selection"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func onlyOnPath(tb testing.TB, names ...string) {
	tb.Helper()
	dir := tb.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700); err != nil {
			tb.Fatalf("write fake %s: %v", name, err)
		}
	}
	tb.Setenv("PATH", dir)
}

//nolint:paralleltest // onlyOnPath needs t.Setenv, which bars t.Parallel.
func TestRouterSkills(t *testing.T) {
	idx := &knowledge.Index{
		Skills: []knowledge.Skill{
			{ID: "project-router"},
			{ID: "go-style"},
			{ID: "dart-style", Languages: []string{"dart"}},
		},
		Generated: []knowledge.Skill{
			{ID: "gopls-navigation", Languages: []string{"go"}, Binary: "gopls"},
			{ID: "dart-navigation", Languages: []string{"dart"}, Binary: "dart"},
		},
	}
	testCases := []struct {
		name      string
		choice    selection.Choice
		ids       []string
		noMCP     bool
		languages detect.Set
		want      []string
	}{
		{
			name:      "a skills install keeps the generated skills it will write",
			choice:    selection.Choice{IDs: []string{"go-style"}},
			ids:       []string{"project-router", "go-style"},
			languages: detect.NewSet(language.Go),
			want:      []string{"project-router", "go-style", "gopls-navigation"},
		},
		{
			name:      "all in a Go project does not name dart-navigation",
			choice:    selection.Choice{All: true},
			ids:       []string{"project-router", "go-style"},
			languages: detect.NewSet(language.Go),
			want:      []string{"project-router", "go-style", "gopls-navigation"},
		},
		{
			name:      "router-only in a mixed project names both",
			choice:    selection.Choice{RouterOnly: true},
			ids:       []string{"project-router"},
			languages: detect.NewSet(language.Go, language.Dart),
			want: []string{
				"project-router",
				"go-style",
				"dart-style",
				"gopls-navigation",
				"dart-navigation",
			},
		},
		{
			name:      "no-mcp writes no generated skill",
			choice:    selection.Choice{IDs: []string{"go-style"}},
			ids:       []string{"project-router", "go-style"},
			noMCP:     true,
			languages: detect.NewSet(language.Go),
			want:      []string{"project-router", "go-style"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			onlyOnPath(t, "gopls", "dart")
			testCase.choice.Languages = testCase.languages
			got := (&Command{noMCP: testCase.noMCP}).routerSkills(
				idx,
				testCase.choice,
				testCase.ids,
				nil,
				nil,
			)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("routerSkills = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRouterSkills_ComponentsWithoutMCPKeepGeneratedSkillsOnDisk(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	idx := &knowledge.Index{
		Skills: []knowledge.Skill{{ID: "project-router"}, {ID: "go-style"}},
		Generated: []knowledge.Skill{
			{ID: "gopls-navigation", Languages: []string{"go"}, Binary: "gopls"},
			{ID: "dart-navigation", Languages: []string{"dart"}, Binary: "dart"},
		},
	}
	installed := []string{"go-style", "gopls-navigation", "commits"}
	choice := selection.Choice{All: true, Languages: detect.NewSet(language.Go)}
	cmd := &Command{noMCP: true, components: []string{"skills"}}
	got := cmd.routerSkills(idx, choice, []string{"project-router", "go-style"}, nil, installed)
	want := []string{"project-router", "go-style", "gopls-navigation"}
	if !slices.Equal(got, want) {
		t.Errorf("routerSkills = %v, want %v", got, want)
	}
}
