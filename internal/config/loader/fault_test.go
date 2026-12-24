package loader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestFaultFile(t *testing.T) {
	t.Parallel()

	bad := errors.New("bad")
	testCases := []struct {
		name string
		err  error
		file *projectfile.File
		want string
	}{
		{"typed error", &fileError{File: "x.yaml", Err: bad}, nil, "x.yaml"},
		{"no file defaults to the base", bad, nil, projectfile.Name},
		{"single file", bad, &projectfile.File{Path: "p.yaml"}, "p.yaml"},
		{
			"merged file by its base",
			bad,
			&projectfile.File{
				Path:    "a + b.yaml + c.yaml (merged)",
				Sources: []string{"a + b.yaml", "c.yaml"},
			},
			"a + b.yaml",
		},
		{
			"a path that only looks merged stays whole",
			bad,
			&projectfile.File{Path: "a.yaml + c.yaml (merged)"},
			"a.yaml + c.yaml (merged)",
		},
		{
			"private path holding the separator stays whole",
			bad,
			&projectfile.File{Path: "/x + y/pulsarules.yaml"},
			"/x + y/pulsarules.yaml",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := faultFile(testCase.err, testCase.file); got != testCase.want {
				t.Fatalf("faultFile() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestFileErrorUnwraps(t *testing.T) {
	t.Parallel()

	cause := errors.New("cause")
	testCases := []struct {
		name    string
		inner   error
		wantMsg string
	}{
		{"plain cause", cause, "cause"},
		{"wrapped cause", fmt.Errorf("outer: %w", cause), "outer: cause"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fault := &fileError{File: "x.yaml", Err: testCase.inner}
			if !errors.Is(fault, cause) || fault.Error() != testCase.wantMsg {
				t.Fatalf("fileError = %v, want it to unwrap to its cause", fault)
			}
		})
	}
}

func TestCapReportShortensAMergedLead(t *testing.T) {
	t.Parallel()

	merged := projectfile.Name + mergedJoin +
		strings.Repeat("d", 1500) + "/.git/" + privateFileName + mergedSuffix
	problem := func(line int) string {
		filler := strings.Repeat("x", 2600)
		return fmt.Sprintf("%s: line %d: k: unknown key %s", merged, line, filler)
	}
	testCases := []struct {
		name       string
		text       string
		wantMarker bool
	}{
		{"one problem keeps its reason", problem(1), false},
		{"two problems are cut at the second lead", problem(1) + "; " + problem(2), true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fault := &fileError{
				File: projectfile.Name, Lead: merged, Err: errors.New(testCase.text),
			}
			got := capReport(fault, nil)
			requireFits(t, errorFinding(got), "unknown key", privateFileName)
			text := got.Error()
			if strings.HasSuffix(text, moreProblems) != testCase.wantMarker ||
				strings.Count(text, mergedSuffix+": ") != 1 || strings.Contains(text, merged) {
				t.Fatalf("capReport() = %.100q ... %.100q", text, text[len(text)-100:])
			}
		})
	}
}

func TestLoadCutsAMergedReportOnlyAtItsOwnLead(t *testing.T) {
	t.Parallel()

	const reason = "an override can only narrow it"
	rows := make([]string, 6)
	for idx := range rows {
		rows[idx] = fmt.Sprintf("  - files: ['lib%d/**']\n    analyzers: "+
			"{'package-level-var/a; .pulsarules.yaml: b': {enabled: true}}", idx)
	}
	base := "version: 1\noverrides:\n" + strings.Join(rows, "\n") + "\n"
	testCases := []struct {
		name       string
		privateLen int
		wantCut    bool
	}{
		{"four problems fit whole", 800, false},
		{"three problems then the marker", 825, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := layout{
				worktree: true, privateLen: testCase.privateLen, base: base,
				private: "version: 1\n",
			}
			_, err := testLoader().Load(spec.build(t), "", config.PresetMinimal)
			if err == nil {
				t.Fatal("Load() = nil, want the narrowing faults")
			}
			kept, cut := strings.CutSuffix(err.Error(), moreProblems)
			kept = strings.TrimSuffix(kept, "; ... and 2 more problems")
			requireFits(t, errorFinding(err), reason, privateFileName)
			if cut != testCase.wantCut || !strings.HasSuffix(kept, reason) ||
				strings.Count(kept, "(merged): overrides[") != strings.Count(kept, reason) {
				t.Fatalf("Load() = %.60q ... %.200q, want whole problems", err, kept)
			}
		})
	}
}

func TestLocateFaultDropsTheRoot(t *testing.T) {
	t.Parallel()

	resolve := func(dir string) (string, error) {
		return "", fmt.Errorf("git -C %s rev-parse: %w", dir, context.DeadlineExceeded)
	}
	testCases := []struct{ name, deep string }{
		{"a short root", ""},
		{"a 3950 byte root", deepOf(3950)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := layout{deep: testCase.deep}.build(t)
			_, err := testLoader().loadLayers(root, resolve, "")
			got := capReport(err, nil)
			requireFits(t, errorFinding(got), "git -C . rev-parse: context deadline exceeded")
			if !errors.Is(got, context.DeadlineExceeded) || strings.Contains(got.Error(), root) {
				t.Fatalf("capReport() = %.120q, want the cause and no root", got)
			}
		})
	}
}

func TestTrackedFault(t *testing.T) {
	t.Parallel()

	set := map[string]any{"private_terms": []any{"acme"}}
	off := false
	testCases := []struct {
		name    string
		file    *projectfile.File
		wantErr string
	}{
		{"no analyzers", &projectfile.File{Path: "p.yaml"}, ""},
		{
			"public param only",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"history-leak": {Params: map[string]any{"other": 1}},
			}},
			"",
		},
		{
			"private param in analyzers",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"history-leak": {Params: set},
			}},
			"p.yaml: analyzers.history-leak.params.private_terms",
		},
		{
			"detect_exempt in analyzers",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"history-leak": {Params: map[string]any{"detect_exempt": []any{"**"}}},
			}},
			"p.yaml: analyzers.history-leak.params.detect_exempt",
		},
		{
			"detect in analyzers",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"history-leak": {Params: map[string]any{"detect": []any{}}},
			}},
			"p.yaml: analyzers.history-leak.params.detect",
		},
		{
			"require_scanned in analyzers",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"history-leak": {Params: map[string]any{"require_scanned": false}},
			}},
			"p.yaml: analyzers.history-leak.params.require_scanned",
		},
		{
			"private param in overrides",
			&projectfile.File{Path: "p.yaml", Overrides: []projectfile.OverrideEntry{
				{Analyzers: map[string]projectfile.AnalyzerEntry{"history-leak": {Params: set}}},
			}},
			"p.yaml: overrides[0].analyzers.history-leak",
		},
		{
			"unguarded id may be switched off",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"commit-size": {Enabled: &off, Severity: "info"},
			}},
			"",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := trackedFault(testCase.file)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("trackedFault = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("trackedFault = %v, want %q", err, testCase.wantErr)
			}
		})
	}
}

func TestTrackedFault_GuardedIDs(t *testing.T) {
	t.Parallel()

	off := false
	testCases := []struct {
		name    string
		file    *projectfile.File
		wantErr string
	}{
		{
			"enabled on a guarded id",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"root-commit": {Enabled: &off},
			}},
			"p.yaml: analyzers.root-commit.enabled",
		},
		{
			"severity on a guarded id",
			&projectfile.File{Path: "p.yaml", Analyzers: map[string]projectfile.AnalyzerEntry{
				"commit-author": {Severity: "info"},
			}},
			"p.yaml: analyzers.commit-author.severity",
		},
		{
			"any override naming a guarded id",
			&projectfile.File{Path: "p.yaml", Overrides: []projectfile.OverrideEntry{
				{Analyzers: map[string]projectfile.AnalyzerEntry{"history-leak": {Enabled: &off}}},
			}},
			"p.yaml: overrides[0].analyzers.history-leak",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := trackedFault(testCase.file)
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("trackedFault = %v, want %q", err, testCase.wantErr)
			}
		})
	}
}

func TestLoadLayers_TrackedFileRefusesPrivateParam(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	write(
		t,
		filepath.Join(root, projectfile.Name),
		"version: 1\nanalyzers:\n  history-leak:\n    params:\n      private_terms: [acme]\n",
	)
	rules := projectfile.Rules{
		AnalyzerIDs: []string{"history-leak"},
		Params: map[string]pass.ParamSchema{
			"history-leak": pass.NewSchema(
				pass.Strings("private_terms", "terms", nil, func(*struct{}, []string) {}),
			),
		},
	}
	_, err := New(rules, "").Load(root, "", "")
	if err == nil || !strings.Contains(err.Error(), "never a tracked file") {
		t.Fatalf("Load error = %v, want the tracked-file refusal", err)
	}
}

func TestLoadLayers_LanguageKeysByLayer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                string
		user, base, private string
		wantErr             string
	}{
		{
			name:    "user languages",
			user:    "version: 1\nlanguages: [go]\n",
			wantErr: "languages is read only",
		},
		{
			name:    "user exclude_languages",
			user:    "version: 1\nexclude_languages: [rust]\n",
			wantErr: "exclude_languages is read only",
		},
		{
			name:    "user language_depth",
			user:    "version: 1\nlanguage_depth: 2\n",
			wantErr: "language_depth is read only",
		},
		{name: "user hooks stay allowed", user: "version: 1\nhooks: {pre-search: {mode: off}}\n"},
		{
			name: "project and private may set them",
			base: "version: 1\nlanguages: [go]\nlanguage_depth: 2\n",
			private: "version: 1\nlanguages: [dart]\nexclude_languages: [rust]\n" +
				"language_depth: 3\n",
		},
		{
			name:    "private empty languages",
			private: "version: 1\nlanguages: []\n",
			wantErr: "languages: must not be empty (omit the key to use detection)",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := layout{base: testCase.base, private: testCase.private, git: true}.build(t)
			userDir := t.TempDir()
			if testCase.user != "" {
				if err := os.MkdirAll(filepath.Join(userDir, userDirName), 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				write(t, filepath.Join(userDir, userDirName, privateFileName), testCase.user)
			}
			_, err := New(projectfile.Rules{}, userDir).Load(root, "", "")
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("Load error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("Load error = %v, want %q", err, testCase.wantErr)
			}
		})
	}
}

func TestTrackedFault_RefusesGatePolicyKeys(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		gate    gatecfg.Entry
		wantErr string
	}{
		{
			"fail_on",
			gatecfg.Entry{Governance: gatecfg.GovernanceEntry{FailOn: "none"}},
			"gate.governance.fail_on",
		},
		{"leak", gatecfg.Entry{Leak: "off"}, "gate.leak"},
		{"env", gatecfg.Entry{Env: []string{"GOFLAGS=-exec=x"}}, "gate.env"},
		{
			"disable",
			gatecfg.Entry{Disable: []gatecfg.Disabled{{ID: "leak", Reason: "noise"}}},
			"gate.disable is read only from the user or private config, never a tracked file",
		},
		{
			"a step without a kind",
			gatecfg.Entry{Steps: gatecfg.Steps{{ID: "go-test", Args: []string{"-run=NONE"}}}},
			`gate.steps "go-test" without a kind is read only from the user or private config`,
		},
		{"validate", gatecfg.Entry{Validate: "off"}, "gate.validate"},
		{"message", gatecfg.Entry{Merge: gatecfg.MergeEntry{Message: "x"}}, "gate.merge.message"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := trackedFault(&projectfile.File{Path: "p.yaml", Gate: testCase.gate})
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("trackedFault = %v, want %q", err, testCase.wantErr)
			}
		})
	}
}
