package governance

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func baselineCommand(t *testing.T, args ...string) *Command {
	t.Helper()
	cmd := New(flags.Environment{})
	flagSet := flag.NewFlagSet("governance", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("parse %v: %v", args, err)
	}
	return cmd
}

func projectWithSource(t *testing.T) string {
	t.Helper()
	const sourceText = "package a\n\nfunc a() { context.Background() }\nfunc b() { context.TODO() }\n"

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(sourceText), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return root
}

func hitAt(line int) finding.Finding {
	return finding.Finding{
		AnalyzerID: "ctx", Severity: finding.SeverityError, File: "a.go", Line: line,
		Message: "background context",
	}
}

func baselineBytes(t *testing.T, root string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, baseline.DefaultName))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	return string(body)
}

func TestWriteBaseline_DryRunWritesNothing(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	cmd := baselineCommand(t, "--baseline", "write", "--include-new", "--all-files")
	var out strings.Builder
	report := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	if err := cmd.writeBaseline(&out, root, report); err != nil {
		t.Fatalf("writeBaseline: %v", err)
	}
	if got := baselineBytes(t, root); got != "" {
		t.Errorf("dry run wrote %q", got)
	}
	if !strings.Contains(out.String(), "create with 2 entries") ||
		!strings.Contains(out.String(), "--apply") {
		t.Errorf("plan = %q", out.String())
	}
}

func TestWriteBaseline_ApplyWritesAndRefusesToGrow(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	all := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	first := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	if err := first.writeBaseline(&strings.Builder{}, root, all); err != nil {
		t.Fatalf("first write: %v", err)
	}
	written := baselineBytes(t, root)
	if !strings.Contains(written, `"count": 2`) {
		t.Fatalf("baseline = %s", written)
	}

	grown := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4), hitAt(1)}}
	second := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	var out strings.Builder
	err := second.writeBaseline(&out, root, grown)
	if !errors.Is(err, command.ErrFindings) {
		t.Errorf("err = %v, want ErrFindings", err)
	}
	if !strings.Contains(out.String(), "refusing to grow") {
		t.Errorf("output = %q", out.String())
	}
	if got := baselineBytes(t, root); got != written {
		t.Errorf("baseline grew: %s", got)
	}
}

func TestWriteBaseline_ApplyDropsStale(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	first := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	all := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	if err := first.writeBaseline(&strings.Builder{}, root, all); err != nil {
		t.Fatalf("first write: %v", err)
	}
	second := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	if err := second.writeBaseline(&strings.Builder{}, root, findings.Report{
		Findings: []finding.Finding{hitAt(3)},
	}); err != nil {
		t.Fatalf("second write: %v", err)
	}
	if got := baselineBytes(t, root); !strings.Contains(got, `"count": 1`) {
		t.Errorf("baseline = %s", got)
	}
}

func TestWriteBaseline_RequiresACompleteRun(t *testing.T) {
	t.Parallel()

	cmd := baselineCommand(t, "--baseline", "write", "--include-new")
	err := cmd.writeBaseline(&strings.Builder{}, t.TempDir(), findings.Report{})
	if !errors.Is(err, command.ErrUsage) {
		t.Errorf("err = %v, want ErrUsage", err)
	}
}

func TestUseBaseline(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	seed := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	known := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	if err := seed.writeBaseline(&strings.Builder{}, root, known); err != nil {
		t.Fatalf("seed: %v", err)
	}
	testCases := []struct {
		name      string
		args      []string
		root      string
		hits      []finding.Finding
		wantNew   int
		wantLines []string
	}{
		{
			name:      "all known",
			args:      []string{"--all-files"},
			root:      root,
			hits:      known.Findings,
			wantLines: []string{"2 known findings suppressed by the baseline"},
		},
		{
			name: "one new", args: []string{"--all-files"}, root: root,
			hits: []finding.Finding{hitAt(3), hitAt(4), hitAt(1)}, wantNew: 1,
			wantLines: []string{"2 known findings suppressed by the baseline"},
		},
		{
			name: "one stale", args: []string{"--all-files"}, root: root,
			hits:      []finding.Finding{hitAt(3)},
			wantLines: []string{"1 known findings", "1 stale baseline entries"},
		},
		{
			name: "stale unjudged on a partial run", args: nil, root: root,
			hits: []finding.Finding{hitAt(3)}, wantLines: []string{"1 known findings"},
		},
		{
			name: "ignore shows everything", args: []string{"--baseline", "ignore"}, root: root,
			hits: known.Findings, wantNew: 2,
		},
		{
			name: "missing baseline behaves as before", args: []string{"--all-files"},
			root: t.TempDir(), hits: known.Findings, wantNew: 2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			cmd := baselineCommand(t, testCase.args...)
			got, err := cmd.useBaseline(
				&out,
				testCase.root,
				findings.Report{Findings: testCase.hits},
			)
			if err != nil {
				t.Fatalf("useBaseline: %v", err)
			}
			if len(got.Findings) != testCase.wantNew {
				t.Errorf("new = %d, want %d", len(got.Findings), testCase.wantNew)
			}
			for _, line := range testCase.wantLines {
				if !strings.Contains(out.String(), line) {
					t.Errorf("output %q lacks %q", out.String(), line)
				}
			}
			if len(testCase.wantLines) == 0 && out.Len() != 0 {
				t.Errorf("unexpected output %q", out.String())
			}
		})
	}
}

func TestCommand_CompleteExcludesModuleRuns(t *testing.T) {
	t.Parallel()

	whole := baselineCommand(t, "--all-files")
	scoped := baselineCommand(t, "--all-files", "--module", "apps/x")
	if got := [2]bool{whole.complete(), scoped.complete()}; got != [2]bool{true, false} {
		t.Errorf("complete whole, scoped = %+v, want [true false]", got)
	}
}

func TestBaselineMode_RejectsUnknownAndStrayApply(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"--baseline", "bogus"},
		{"--apply"},
		{"--baseline", "write", "--apply", "--all-files", "--module", "apps/x"},
	} {
		err := baselineCommand(t, args...).checkBaseline()
		if !errors.Is(err, command.ErrUsage) {
			t.Errorf("%v: err = %v, want ErrUsage", args, err)
		}
	}
}

func TestUseBaseline_AnyNewFindingFailsOnlyWithABaseline(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	seed := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	known := findings.Report{Findings: []finding.Finding{hitAt(3)}}
	if err := seed.writeBaseline(&strings.Builder{}, root, known); err != nil {
		t.Fatalf("seed: %v", err)
	}
	warn := hitAt(1)
	warn.Severity = finding.SeverityWarning
	testCases := []struct {
		name     string
		root     string
		wantFail bool
	}{
		{name: "baseline present", root: root, wantFail: true},
		{name: "baseline missing", root: t.TempDir(), wantFail: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cmd := baselineCommand(t, "--all-files")
			report := findings.Report{Findings: []finding.Finding{warn, warn}}
			got, err := cmd.useBaseline(&strings.Builder{}, testCase.root, report)
			if err != nil {
				t.Fatalf("useBaseline: %v", err)
			}
			if got.HasErrors() != testCase.wantFail {
				t.Errorf("HasErrors = %v, want %v", got.HasErrors(), testCase.wantFail)
			}
		})
	}
}

func TestBindBaseline_ParsesFlags(t *testing.T) {
	t.Parallel()

	cmd := baselineCommand(t, "--baseline", "write", "--baseline-file", "b.json", "--include-new")
	want := baselineOpts{mode: "write", file: "b.json", includeNew: true}
	if cmd.baseline != want {
		t.Errorf("baseline = %+v, want %+v", cmd.baseline, want)
	}
}

func TestWriteBaseline_FirstWriteRecordsEverything(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	cmd := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	var out strings.Builder
	report := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	if err := cmd.writeBaseline(&out, root, report); err != nil {
		t.Fatalf("writeBaseline: %v", err)
	}
	if !strings.Contains(out.String(), "create with 2 entries") {
		t.Errorf("plan = %q", out.String())
	}
	if got := baselineBytes(t, root); !strings.Contains(got, `"count": 2`) {
		t.Errorf("baseline = %s", got)
	}
}

func TestWriteBaseline_RefusalWritesNothing(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	seed := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	one := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(4)}}
	if err := seed.writeBaseline(&strings.Builder{}, root, one); err != nil {
		t.Fatalf("seed: %v", err)
	}
	before := baselineBytes(t, root)
	cmd := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	grown := findings.Report{Findings: []finding.Finding{hitAt(3), hitAt(1)}}
	err := cmd.writeBaseline(&strings.Builder{}, root, grown)
	if !errors.Is(err, command.ErrFindings) {
		t.Errorf("err = %v, want ErrFindings", err)
	}
	if got := baselineBytes(t, root); got != before {
		t.Errorf("refusal rewrote the baseline: %s", got)
	}
}

func TestUseBaseline_ExplainsWhyAWarningFails(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	seed := baselineCommand(t, "--baseline", "write", "--apply", "--all-files")
	if err := seed.writeBaseline(&strings.Builder{}, root, findings.Report{
		Findings: []finding.Finding{hitAt(3)},
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var out strings.Builder
	cmd := baselineCommand(t, "--all-files")
	if _, err := cmd.useBaseline(&out, root, findings.Report{
		Findings: []finding.Finding{hitAt(3), hitAt(1)},
	}); err != nil {
		t.Fatalf("useBaseline: %v", err)
	}
	if !strings.Contains(out.String(), "1 new findings (the baseline fails on any new finding)") {
		t.Errorf("output = %q", out.String())
	}
}

func TestSettle_NewExternalErrorSurvivesABaselinedIRTwin(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	own := hitAt(3)
	own.AnalyzerID, own.Severity = "stray-output", finding.SeverityWarning
	external := own
	external.AnalyzerID, external.Tool, external.Severity = "biome-lint/noconsole", "biome-lint", finding.SeverityError
	seed := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	if err := seed.writeBaseline(
		&strings.Builder{},
		root,
		findings.Report{Findings: []finding.Finding{own}},
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cmd := baselineCommand(t, "--all-files")
	got, err := cmd.settle(
		&strings.Builder{},
		root,
		findings.Report{Findings: []finding.Finding{own, external}},
	)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if len(got.Findings) != 1 || got.Findings[0] != external || !got.HasErrors() {
		t.Errorf("got %+v, want only %+v", got.Findings, external)
	}
}

func TestWriteBaseline_RefusesAPartialRead(t *testing.T) {
	t.Parallel()

	root := projectWithSource(t)
	cmd := baselineCommand(t, "--baseline", "write", "--apply", "--include-new", "--all-files")
	report := findings.Report{
		Findings: []finding.Finding{hitAt(3)},
		Gaps:     []string{"1 dart files could not be read: boom"},
	}
	err := cmd.writeBaseline(&strings.Builder{}, root, report)
	if !errors.Is(err, command.ErrUnjudged) {
		t.Fatalf("err = %v, want %v", err, command.ErrUnjudged)
	}
	if got := baselineBytes(t, root); got != "" {
		t.Errorf("a partial read wrote %q", got)
	}
}
