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
