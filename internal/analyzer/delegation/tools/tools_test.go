package tools

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestProbe(t *testing.T) {
	t.Parallel()

	look := func(name string) (string, error) {
		if name == "ruff" {
			return "/opt/acme/bin/ruff", nil
		}
		return "", errors.New("not found")
	}
	known := []Tool{
		{Name: "golangci-lint", Analyzer: "golangci-lint"},
		{Name: "ruff", Analyzer: "ruff"},
		{Name: "ruff", Analyzer: "formatter-drift"},
		{Name: "gofumpt", Analyzer: "formatter-drift"},
		{Name: "golangci-lint", Analyzer: "golangci-lint"},
	}
	want := []Status{
		{Name: "golangci-lint", Analyzers: []string{"golangci-lint"}},
		{
			Name: "ruff", Path: "/opt/acme/bin/ruff", Found: true,
			Analyzers: []string{"ruff", "formatter-drift"},
		},
		{Name: "gofumpt", Analyzers: []string{"formatter-drift"}},
	}
	type row struct {
		name, path string
		found      bool
	}
	rowOf := func(status Status) row { return row{status.Name, status.Path, status.Found} }
	got := Probe(known, look, nil)
	if len(got) != len(want) {
		t.Fatalf("Probe() = %+v, want %+v", got, want)
	}
	for idx, status := range got {
		if rowOf(status) != rowOf(want[idx]) ||
			!slices.Equal(status.Analyzers, want[idx].Analyzers) {
			t.Errorf("Probe()[%d] = %+v, want %+v", idx, status, want[idx])
		}
	}
}

func TestProbe_Languages(t *testing.T) {
	t.Parallel()

	looked := []string{}
	look := func(name string) (string, error) {
		looked = append(looked, name)
		return "", errors.New("not found")
	}
	hasDart := func(id language.ID) bool { return id == language.Dart }
	known := []Tool{
		{Name: "golangci-lint", Analyzer: "golangci-lint", Languages: []language.ID{language.Go}},
		{Name: "dart", Analyzer: "dart-syntax", Languages: []language.ID{language.Dart}},
		{Name: "make", Analyzer: "custom"},
	}
	got := Probe(known, look, hasDart)
	if !got[0].NotApplicable || got[1].NotApplicable || got[2].NotApplicable {
		t.Errorf("NotApplicable = %v %v %v, want true false false",
			got[0].NotApplicable, got[1].NotApplicable, got[2].NotApplicable)
	}
	if !slices.Equal(looked, []string{"dart", "make"}) {
		t.Errorf("looked up %v, want [dart make]", looked)
	}
	if !slices.Equal(got[0].Languages, []language.ID{language.Go}) {
		t.Errorf("Languages = %v, want [go]", got[0].Languages)
	}
}

func TestProbe_UnionsLanguagesPerName(t *testing.T) {
	t.Parallel()

	look := func(string) (string, error) { return "/opt/acme/bin/biome", nil }
	known := []Tool{
		{Name: "biome", Analyzer: "biome-lint", Languages: []language.ID{language.TypeScript}},
		{
			Name: "biome", Analyzer: "formatter-drift",
			Languages: []language.ID{language.TypeScript, language.JavaScript, language.Svelte},
		},
	}
	has := func(lang language.ID) bool { return lang == language.JavaScript }
	got := Probe(known, look, has)
	if len(got) != 1 || got[0].NotApplicable || !got[0].Found {
		t.Fatalf("Probe() = %+v, want one applicable, found biome row", got)
	}
}
