package gate

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

func TestCommand_Run_ExitMapping(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		result  report.Report
		wantErr error
		wantOut string
	}{
		{name: "a passing report exits 0", result: passing(), wantOut: "verdict: pass"},
		{
			name: "a failing step exits 1", result: failing(),
			wantErr: command.ErrFindings, wantOut: "verdict: fail",
		},
		{
			name: "a step that could not run exits 2", result: incomplete(),
			wantErr: command.ErrUnjudged, wantOut: "verdict: incomplete",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: testCase.result}
			out, err := runGate(t, fix.featDir, rec, gatecfg.Entry{})
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if !strings.Contains(out, testCase.wantOut) {
				t.Errorf("output = %q, want it to contain %q", out, testCase.wantOut)
			}
		})
	}
}

func TestCommand_Run_BuildsThePlanFromTheBranch(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	if _, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	ids := make([]string, 0, len(rec.plan))
	for _, step := range rec.plan {
		ids = append(ids, step.ID)
	}
	if want := []string{"governance", "history", "leak"}; !slices.Equal(ids, want) {
		t.Errorf("plan ids = %v, want %v", ids, want)
	}
	wantMeta := report.Meta{
		Project: ".", Branch: "feat", Target: "main", Range: "main..HEAD",
		Base: rec.opts.Meta.Base, Head: rec.opts.Meta.Head, Scope: "changed",
		Stage: "merge", StageOrigin: "profile",
	}
	if rec.opts.Meta != wantMeta || rec.opts.Meta.Base == "" || rec.opts.Meta.Head == "" {
		t.Errorf("meta = %+v, want %+v with a base and a head", rec.opts.Meta, wantMeta)
	}
	if !rec.scratchReady {
		t.Errorf("the tmp dir %q and log dir %q did not exist when the steps ran",
			rec.opts.TmpDir, rec.opts.LogDir)
	}
	if !strings.HasPrefix(rec.opts.TmpDir, rec.scratchRoot) || rec.scratchRoot == "" {
		t.Errorf("tmp dir %q is not under the scratch root %q", rec.opts.TmpDir, rec.scratchRoot)
	}
	if rec.opts.Binary != "pulsarules_cli" || rec.opts.LogDir == "" || rec.opts.TmpDir == "" {
		t.Errorf("options = %+v, want the binary, a log dir and a tmp dir", rec.opts)
	}
}

func TestCommand_Run_Flags(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		args       []string
		entry      gatecfg.Entry
		wantFailOn string
		wantRange  string
		wantTarget string
		wantSkips  []string
	}{
		{
			name:       "fail on any finding by default",
			wantFailOn: "info",
			wantRange:  "main..HEAD",
			wantTarget: "main",
		},
		{
			name: "fail-on warning overrides the default", args: []string{"--fail-on", "warning"},
			wantFailOn: "warning", wantRange: "main..HEAD", wantTarget: "main",
		},
		{
			name:       "the config threshold stands without a flag",
			entry:      gatecfg.Entry{Governance: gatecfg.GovernanceEntry{FailOn: "error"}},
			wantFailOn: "error", wantRange: "main..HEAD", wantTarget: "main",
		},
		{
			name:       "range and target flags win",
			args:       []string{"--range", "HEAD~1..HEAD", "--target", "feat"},
			wantFailOn: "info",
			wantRange:  "HEAD~1..HEAD",
			wantTarget: "feat",
		},
		{
			name:       "skip marks a step skipped",
			args:       []string{"--skip", "leak"},
			wantFailOn: "info",
			wantRange:  "main..HEAD",
			wantTarget: "main",
			wantSkips:  []string{"leak"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: passing()}
			if _, err := runGate(
				t,
				fix.featDir,
				rec,
				testCase.entry,
				testCase.args...); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := rec.opts.Settings.FailOn; got != testCase.wantFailOn {
				t.Errorf("fail_on = %q, want %q", got, testCase.wantFailOn)
			}
			if rec.opts.Meta.Range != testCase.wantRange ||
				rec.opts.Meta.Target != testCase.wantTarget {
				t.Errorf("meta = %+v, want range %q target %q",
					rec.opts.Meta, testCase.wantRange, testCase.wantTarget)
			}
			var skipped []string
			for _, step := range rec.plan {
				if step.Status == gateplan.StatusSkipped {
					skipped = append(skipped, step.ID)
				}
			}
			if !slices.Equal(skipped, testCase.wantSkips) {
				t.Errorf("skipped = %v, want %v", skipped, testCase.wantSkips)
			}
		})
	}
}

func TestCommand_Run_JSON(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: failing()}
	out, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}, "--format", "json")
	if !errors.Is(err, command.ErrFindings) {
		t.Fatalf("err = %v, want findings", err)
	}
	var doc struct {
		Verdict string `json:"verdict"`
		Branch  string `json:"branch"`
	}
	if jsonErr := json.Unmarshal([]byte(out), &doc); jsonErr != nil {
		t.Fatalf("output is not json: %v\n%s", jsonErr, out)
	}
	if doc.Verdict != "fail" || doc.Branch != "feat" {
		t.Errorf("json = %+v, want verdict fail on feat", doc)
	}
}

func TestCommand_Run_Refusals(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{
			name:    "unknown format is a usage error",
			args:    []string{"--format", "yaml"},
			wantErr: command.ErrUsage,
		},
		{
			name:    "unknown fail-on is a usage error",
			args:    []string{"--fail-on", "loud"},
			wantErr: command.ErrUsage,
		},
		{
			name:    "a stray argument is a usage error",
			args:    []string{"extra"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: passing()}
			_, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}, testCase.args...)
			if !errors.Is(err, testCase.wantErr) || rec.called != 0 {
				t.Errorf(
					"err = %v, runs = %d, want %v and no run",
					err,
					rec.called,
					testCase.wantErr,
				)
			}
		})
	}
}

func TestCommand_Run_NoRepositoryCannotJudge(t *testing.T) {
	t.Parallel()
	rec := &recorder{result: passing()}
	out, err := runGate(t, t.TempDir(), rec, gatecfg.Entry{})
	if !errors.Is(err, command.ErrUnjudged) || rec.called != 0 {
		t.Errorf("err = %v, runs = %d, out = %q, want unjudged and no run", err, rec.called, out)
	}
}

func goFixture(tb testing.TB) fixture {
	tb.Helper()
	fix := newFixture(tb)
	commitFile(tb, fix.featDir, "go.mod", "module example.test/demo\n\ngo 1.27\n")
	return fix
}

func TestCommand_Run_RefusesAStage(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "an unknown stage", args: []string{"--stage", "tag"},
			want: "--stage must be merge or release",
		},
		{
			name: "release over a changed scope",
			args: []string{"--stage", "release", "--scope", "changed"},
			want: "release judges the whole repository and refuses --scope changed",
		},
		{
			name: "a printed release over a changed scope",
			args: []string{"--print", "--stage", "release", "--scope", "changed"},
			want: "release judges the whole repository and refuses --scope changed",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := goFixture(t)
			rec := &recorder{result: passing()}
			_, err := runGate(t, fix.featDir, rec, gatecfg.Entry{}, testCase.args...)
			if !errors.Is(err, command.ErrUsage) || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("err = %v, want a usage error saying %q", err, testCase.want)
			}
			if rec.called != 0 {
				t.Errorf("a refused command ran %d times", rec.called)
			}
		})
	}
}

func TestCommand_Run_Stage(t *testing.T) {
	t.Parallel()
	const adds = "stage adds: go-test -race -count=1\n"
	skipped := gatecfg.Entry{Disable: []gatecfg.Disabled{{ID: "go-test", Reason: "no tests"}}}
	testCases := []struct {
		name  string
		entry gatecfg.Entry
		args  []string
		want  []string
		deny  string
	}{
		{
			name: "a run without a stage reports the merge default",
			want: []string{"stage: merge (profile)\n", "governance scope: changed\n"},
			deny: "stage adds:",
		},
		{
			name: "a release run reports what it added", args: []string{"--stage", "release"},
			want: []string{"stage: release (flag)\n", adds, "governance scope: full\n"},
		},
		{
			name: "release takes a full scope",
			args: []string{"--stage", "release", "--scope", "full"},
			want: []string{"stage: release (flag)\n", "governance scope: full\n"},
		},
		{
			name: "the json report names the stage",
			args: []string{"--stage", "release", "--format", "json"},
			want: []string{
				`"stage": "release"`, `"stage_origin": "flag"`,
				`"stage_args": "go-test -race -count=1"`,
			},
		},
		{
			name: "the printed release shows the stage and what it adds",
			args: []string{"--print", "--stage", "release"},
			want: []string{
				", scope full (flag), stage release (flag)\n", adds,
				"go test -p 4 -json -race -count=1 ./...", "profile + flag (stage)",
				"--scope full --all-files",
			},
		},
		{
			name: "the printed merge stage asked by flag",
			args: []string{"--print", "--stage", "merge"},
			want: []string{", scope changed (profile), stage merge (flag)\n"},
			deny: "stage adds:",
		},
		{
			name: "the printed plan without a stage names none", args: []string{"--print"},
			want: []string{", scope changed (profile)\n"}, deny: ", stage ",
		},
		{
			name: "the printed json release",
			args: []string{"--print", "--format", "json", "--stage", "release"},
			want: []string{
				`"stage": "release"`, `"stage_origin": "flag"`, `"scope_origin": "flag"`,
				`"stage_args": "go-test -race -count=1"`,
			},
		},
		{
			name: "a step that does not run adds nothing", entry: skipped,
			args: []string{"--stage", "release"},
			want: []string{"stage: release (flag)\n"}, deny: "stage adds:",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assertGateShows(t, testCase.entry, testCase.args, testCase.want, testCase.deny)
		})
	}
}

func TestCommand_Run_StageOnAReplacedStep(t *testing.T) {
	t.Parallel()
	const lacks = "stage lacks, step replaced by the repo: go-test -race -count=1\n"
	replaced := func(kind string, run ...string) gatecfg.Entry {
		return gatecfg.Entry{Steps: gatecfg.Steps{
			{ID: "go-test", Kind: kind, Run: run, Layer: gatecfg.LayerPrivate},
		}}
	}
	replacedAndSkipped := replaced("test", "go", "test", "./...")
	replacedAndSkipped.Disable = []gatecfg.Disabled{{ID: "go-test", Reason: "no tests"}}
	testCases := []struct {
		name  string
		entry gatecfg.Entry
		args  []string
		want  []string
		deny  string
	}{
		{
			name:  "a release run names what a replaced step lacks",
			entry: replaced("test", "go", "test", "./..."), args: []string{"--stage", "release"},
			want: []string{"stage: release (flag)\n", lacks}, deny: "stage adds:",
		},
		{
			name:  "the json report names what a rewritten command lacks",
			entry: replaced("", "go", "test", "./..."),
			args:  []string{"--stage", "release", "--format", "json"},
			want:  []string{`"stage_lacks": "go-test -race -count=1"`},
		},
		{
			name:  "the printed release names what a replaced step lacks",
			entry: replaced("test", "go", "test", "./..."),
			args:  []string{"--print", "--stage", "release"},
			want:  []string{", stage release (flag)\n", lacks},
		},
		{
			name:  "the printed json names what a replaced step lacks",
			entry: replaced("", "make", "test"),
			args:  []string{"--print", "--format", "json", "--stage", "release"},
			want:  []string{`"stage_lacks": "go-test -race -count=1"`},
		},
		{
			name:  "a replaced step that carries the flags lacks nothing",
			entry: replaced("test", "go", "test", "-race", "-count=1", "./..."),
			args:  []string{"--print", "--stage", "release"},
			want:  []string{", stage release (flag)\n"}, deny: "stage lacks",
		},
		{
			name:  "the merge stage asks no flag of a replaced step",
			entry: replaced("test", "go", "test", "./..."),
			args:  []string{"--print", "--stage", "merge"},
			want:  []string{", stage merge (flag)\n"}, deny: "stage lacks",
		},
		{
			name: "a replaced step that does not run lacks nothing", entry: replacedAndSkipped,
			args: []string{"--stage", "release"},
			want: []string{"stage: release (flag)\n"}, deny: "stage lacks",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assertGateShows(t, testCase.entry, testCase.args, testCase.want, testCase.deny)
		})
	}
}

func assertGateShows(tb testing.TB, entry gatecfg.Entry, args, want []string, deny string) {
	tb.Helper()
	fix := goFixture(tb)
	out, err := runGate(tb, fix.featDir, &recorder{result: passing()}, entry, args...)
	if err != nil {
		tb.Fatalf("Run: %v\n%s", err, out)
	}
	for _, shown := range want {
		if !strings.Contains(out, shown) {
			tb.Errorf("output lacks %q:\n%s", shown, out)
		}
	}
	if deny != "" && strings.Contains(out, deny) {
		tb.Errorf("output has %q:\n%s", deny, out)
	}
}
