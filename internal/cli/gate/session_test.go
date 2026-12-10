package gate

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
)

func realLoad(userDir string) func(string) (*projectfile.File, error) {
	layered := loader.New(registry.ConfigRules(), userDir)
	return func(root string) (*projectfile.File, error) { return layered.Load(root, "", "") }
}

func TestCommand_Run_NoConfigFileJudgesWithDefaults(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	cmd := &Command{}
	rest := parse(t, cmd, "--project", fix.featDir)
	collab := deps(rec, gatecfg.Entry{}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	collab.LoadConfig = realLoad(t.TempDir())
	var out bytes.Buffer
	if err := cmd.Run(context.Background(), &out, collab, rest); err != nil {
		t.Fatalf("Run with no config file: %v", err)
	}
	if rec.called != 1 || rec.opts.Meta.Target != "main" {
		t.Errorf("runs = %d, target = %q, want one run on main", rec.called, rec.opts.Meta.Target)
	}
}

func TestVerdictError_IncompleteIsOneLine(t *testing.T) {
	t.Parallel()
	err := verdictError(incomplete())
	if !errors.Is(err, command.ErrUnjudged) || strings.Contains(err.Error(), "\n") {
		t.Errorf("err = %q, want unjudged on one line", err.Error())
	}
}

func TestPrepare_PlanFromTheLoadedConfig(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	collab := deps(rec, gatecfg.Entry{Validate: "auto"}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	collab.Overlays = "acme"
	collab.LoadConfig = func(string) (*projectfile.File, error) {
		return &projectfile.File{
			Gate:      gatecfg.Entry{Validate: "auto"},
			Delegated: []projectfile.DelegatedEntry{{ID: "vet"}, {ID: "api"}},
		}, nil
	}
	sess, err := prepare(collab, judgement{}, "", "")
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	ids := make([]string, 0, len(sess.plan))
	for _, step := range sess.plan {
		ids = append(ids, step.ID)
		if step.ID == "governance" && step.Options["delegated"] != "api,vet" {
			t.Errorf("delegated = %q, want api,vet", step.Options["delegated"])
		}
	}
	if !slices.Contains(ids, "validate") {
		t.Errorf("plan ids = %v, want the validate step with an overlay configured", ids)
	}
}

func TestPrepare_UnknownTargetCannotJudge(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	out, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}, "--target", "nosuch")
	if !errors.Is(err, command.ErrUnjudged) || rec.called != 0 {
		t.Errorf("err = %v, runs = %d, out = %q, want unjudged and no run", err, rec.called, out)
	}
}
