package gatecfg

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestEntryOverlaid(t *testing.T) {
	t.Parallel()

	reruns := 2
	base := Entry{
		Target: "main", Parallel: 2, Leak: "optional",
		Targets: map[string]string{"test": "test", "build": "build"},
		Steps: Steps{
			{ID: "go-test", Kind: "test", Run: []string{"go", "test"}},
			{ID: "vet", Kind: "build", Run: []string{"go", "vet"}},
		},
	}
	private := Entry{
		Target: "trunk", FlakeReruns: &reruns, Governance: GovernanceEntry{FailOn: "warning"},
		Targets: map[string]string{"test": "test:race"},
		Steps: Steps{
			{ID: "go-test", Kind: "test", Run: []string{"go", "test", "-race"}},
			{ID: "extra", Kind: "lint", Run: []string{"lint"}},
		},
	}
	got := base.Overlaid(private)
	type scalars struct {
		target, leak, failOn string
		parallel, reruns     int
	}
	gotScalars := scalars{
		got.Target, got.Leak, got.Governance.FailOn, got.Parallel, *got.FlakeReruns,
	}
	if want := (scalars{"trunk", "optional", "warning", 2, 2}); gotScalars != want {
		t.Fatalf("Overlaid() scalars = %+v, want %+v", gotScalars, want)
	}
	if got.Targets["test"] != "test:race" || got.Targets["build"] != "build" {
		t.Fatalf("Overlaid().Targets = %v", got.Targets)
	}
	wantIDs := []string{"go-test", "vet", "extra"}
	gotIDs := make([]string, 0, len(got.Steps))
	for _, step := range got.Steps {
		gotIDs = append(gotIDs, step.ID)
	}
	if !slices.Equal(gotIDs, wantIDs) || !slices.Equal(got.Steps[0].Run, private.Steps[0].Run) {
		t.Fatalf("Overlaid().Steps = %+v, want ids %v with the private run", got.Steps, wantIDs)
	}
}

func TestStepsTrust(t *testing.T) {
	t.Parallel()

	steps := Steps{{ID: "one"}, {ID: "two"}}
	steps.MarkTrust(pass.TrustPending)
	if got := steps.Pending(); len(got) != 2 {
		t.Fatalf("Pending() = %v, want both steps", got)
	}
	steps[0].Trust = pass.TrustImplicit
	steps.MarkTrustFault("record unreadable")
	if steps[0].TrustFault != "" || steps[1].TrustFault != "record unreadable" {
		t.Fatalf("faults = %q and %q", steps[0].TrustFault, steps[1].TrustFault)
	}
	steps.GrantPending()
	if got := steps.Pending(); len(got) != 0 || steps[1].Trust != pass.TrustGranted {
		t.Fatalf("after GrantPending() pending = %v, trust = %v", got, steps[1].Trust)
	}
}
