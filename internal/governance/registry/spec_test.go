package registry

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestIDs_NoDuplicates(t *testing.T) {
	t.Parallel()

	seen := make(map[string]bool)
	for _, id := range specIDs() {
		if seen[id] {
			t.Errorf("duplicate analyzer id %q", id)
		}
		seen[id] = true
	}
}

func TestDelegatedFormats(t *testing.T) {
	t.Parallel()

	if !slices.Contains(ConfigRules().DelegatedFormats, "dart-analyze-json") {
		t.Fatalf(
			"ConfigRules().DelegatedFormats = %v, want dart-analyze-json",
			ConfigRules().DelegatedFormats,
		)
	}
}

func TestConfigurableIDs(t *testing.T) {
	t.Parallel()

	listed := configurableIDs()
	for _, spec := range specs() {
		if got := slices.Contains(listed, spec.ID); got == spec.internal {
			t.Errorf("%q: listed = %v, internal flag = %v", spec.ID, got, spec.internal)
		}
	}
	for _, hidden := range []string{"delegated-command"} {
		if slices.Contains(listed, hidden) {
			t.Fatalf("configurableIDs() = %v, want %q hidden", listed, hidden)
		}
	}
}

func TestBuild_GatesAreOrdered(t *testing.T) {
	t.Parallel()

	spec := func(id string, gate Gate) entry {
		return viaDeps(pass.Descriptor{ID: id}, gate, func(Deps) pass.Analyzer { return nil })
	}
	table := []entry{
		spec("full", GateFullOnly), spec("static", GateStatic), spec("arch", GateArch),
		spec("lint", GateLint),
	}
	testCases := []struct {
		name    string
		maxGate Gate
		want    []string
	}{
		{name: "static", maxGate: GateStatic, want: []string{"static"}},
		{name: "arch", maxGate: GateArch, want: []string{"static", "arch"}},
		{name: "lint", maxGate: GateLint, want: []string{"static", "arch", "lint"}},
		{name: "full", maxGate: GateFullOnly, want: []string{"full", "static", "arch", "lint"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			built := build(table, Deps{}, testCase.maxGate)
			got := make([]string, len(built))
			for idx, analyzer := range built {
				got[idx] = analyzer.ID
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("built %v, want %v", got, testCase.want)
			}
		})
	}
}
