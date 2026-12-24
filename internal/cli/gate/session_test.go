package gate

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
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

func TestPrepare_FlagsShowInTheOrigin(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	collab := deps(rec, gatecfg.Entry{}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	judge := judgement{target: "main", failOn: "error", skips: []string{"leak"}}

	sess, err := prepare(collab, judge, "", "HEAD~1..HEAD")
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}

	got := map[string][]gateplan.Origin{}
	for _, step := range sess.plan {
		got[step.ID] = step.Origin
	}
	profile := gateplan.Origin{Layer: gatecfg.LayerProfile}
	flagged := func(key gatecfg.Key) gateplan.Origin {
		return gateplan.Origin{Layer: gatecfg.LayerFlag, Key: key}
	}
	want := map[string][]gateplan.Origin{
		"governance": {profile, flagged(gatecfg.KeyFailOn)},
		"history":    {profile, flagged(gatecfg.KeyFailOn), flagged(gatecfg.KeyRange)},
		"leak":       {profile, flagged(gatecfg.KeyRange), flagged(gatecfg.KeySkip)},
	}
	for id, origin := range want {
		if !slices.Equal(got[id], origin) {
			t.Errorf("origin of %s = %v, want %v", id, got[id], origin)
		}
	}
}

func TestPrepare_StepFlagShowsOnTheStepsItLeavesOut(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	collab := deps(rec, gatecfg.Entry{}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)

	sess, err := prepare(collab, judgement{target: "main", steps: []string{"leak"}}, "", "")
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}

	got := map[string][]gateplan.Origin{}
	for _, step := range sess.plan {
		got[step.ID] = step.Origin
	}
	want := []gateplan.Origin{
		{Layer: gatecfg.LayerProfile}, {Layer: gatecfg.LayerFlag, Key: gatecfg.KeyStep},
	}
	if !slices.Equal(got["governance"], want) {
		t.Errorf("origin of governance = %v, want %v", got["governance"], want)
	}
	wantLeak := []gateplan.Origin{
		{Layer: gatecfg.LayerProfile}, {Layer: gatecfg.LayerFlag, Key: gatecfg.KeyTarget},
	}
	if !slices.Equal(got["leak"], wantLeak) {
		t.Errorf("origin of leak = %v, want %v", got["leak"], wantLeak)
	}
}

func TestPrepare_GoLintShowsTheFlagThatUncoveredIt(t *testing.T) {
	t.Parallel()
	profile := gateplan.Origin{Layer: gatecfg.LayerProfile}
	bySkip := gateplan.Origin{Layer: gatecfg.LayerFlag, Key: gatecfg.KeySkip}
	byStep := gateplan.Origin{Layer: gatecfg.LayerFlag, Key: gatecfg.KeyStep}
	testCases := []struct {
		name  string
		judge judgement
		want  []gateplan.Origin
	}{
		{name: "governance covers the lint", want: []gateplan.Origin{profile}},
		{
			name:  "skipping governance brings the lint back",
			judge: judgement{skips: []string{"governance"}},
			want:  []gateplan.Origin{profile, bySkip},
		},
		{
			name:  "choosing the lint alone brings it back",
			judge: judgement{steps: []string{"go-lint"}},
			want:  []gateplan.Origin{profile, byStep},
		},
		{
			name:  "choosing another step names the flag once",
			judge: judgement{steps: []string{"leak"}},
			want:  []gateplan.Origin{profile, byStep},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			commitFile(t, fix.featDir, "go.mod", "module example.test/demo\n\ngo 1.27\n")
			collab := deps(&recorder{}, gatecfg.Entry{}, t.TempDir())
			collab.OpenRepository = openAt(fix.featDir)

			sess, err := prepare(collab, testCase.judge, "", "")
			if err != nil {
				t.Fatalf("prepare: %v", err)
			}

			at := slices.IndexFunc(sess.plan, func(step gateplan.Step) bool {
				return step.ID == "go-lint"
			})
			if at < 0 || !slices.Equal(sess.plan[at].Origin, testCase.want) {
				t.Errorf("plan = %+v, want go-lint with origin %v", sess.plan, testCase.want)
			}
		})
	}
}

func TestPrepare_EachRunnerTargetShowsItsOwnLayer(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.featDir, "go.mod", "module example.test/demo\n\ngo 1.27\n")
	userDir := t.TempDir()
	writeConfig(t, loader.UserFile(userDir),
		"version: 1\ngate:\n  runner: task\n  targets: {test: user-test, build: user-build}\n")
	writeConfig(t, filepath.Join(fix.featDir, ".pulsarules.yaml"),
		"version: 1\ngate:\n  targets: {lint: project-lint}\n")
	writeConfig(t, filepath.Join(fix.mainDir, ".git", "pulsarules.yaml"),
		"version: 1\ngate:\n  targets: {build: private-build}\n")
	collab := deps(&recorder{}, gatecfg.Entry{}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	collab.LoadConfig = realLoad(userDir)

	sess, err := prepare(collab, judgement{target: "main"}, "", "")
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}

	got := map[string][]gateplan.Origin{}
	for _, step := range sess.plan {
		got[step.ID] = step.Origin
	}
	runner := gateplan.Origin{Layer: gatecfg.LayerUser, Key: gatecfg.KeyRunner}
	want := map[string][]gateplan.Origin{
		"build": {runner, {Layer: gatecfg.LayerPrivate, Key: "targets.build"}},
		"test":  {runner, {Layer: gatecfg.LayerUser, Key: "targets.test"}},
		"lint":  {runner, {Layer: gatecfg.LayerProject, Key: "targets.lint"}},
	}
	for id, origin := range want {
		if !slices.Equal(got[id], origin) {
			t.Errorf("origin of %s = %v, want %v", id, got[id], origin)
		}
	}
}
