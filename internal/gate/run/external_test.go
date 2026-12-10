package run

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

func TestRunner_MissingToolUnderMemoryCapIsUnavailable(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{plan: []scripted{{exit: 1, err: errExit}, {}}}
	settings := gatecfg.Settings{MemoryMax: "1G", FlakeReruns: 1}
	step := extStep("absent", "pulsarules-no-such-tool-xyz", "--version")
	got := newRunner(t, fake, settings).Run(t.Context(), gate.Plan{step})
	if len(fake.calls) != 0 || got.Steps[0].Status != report.Unavailable || got.ExitCode() != 2 {
		t.Errorf(
			"calls = %d step = %+v, want unavailable, exit 2, no run",
			len(fake.calls),
			got.Steps[0],
		)
	}
}

func TestRunner_ExternalLogIsOwnerOnly(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{plan: []scripted{{out: "ok"}}}
	got := newRunner(
		t,
		fake,
		gatecfg.Settings{},
	).Run(t.Context(), gate.Plan{extStep("b", "go", "build")})
	stat, err := os.Stat(got.Steps[0].Log)
	if err != nil {
		t.Fatalf("stat log %q: %v", got.Steps[0].Log, err)
	}
	if stat.Mode().Perm() != 0o600 {
		t.Errorf("log mode = %v, want 0600", stat.Mode().Perm())
	}
}
