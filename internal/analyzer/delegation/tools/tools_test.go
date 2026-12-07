package tools

import (
	"errors"
	"slices"
	"testing"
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
	got := Probe(known, look)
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
