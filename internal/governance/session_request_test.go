package governance

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestSession_Analyze_CommitMsgBelongsToTheRequest(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	sess := NewSession(nil, idx, testCatalog(t), nil)

	testCases := []struct {
		name      string
		commitMsg string
		want      bool
	}{
		{"an invalid message is linted", "bad commit message", true},
		{"the next request carries none, so nothing is linted", "", false},
		{"the same session lints a later message again", "still bad", true},
	}
	for _, testCase := range testCases {
		got := sess.Analyze(Request{Scope: ScopeCommit, CommitMsg: testCase.commitMsg}).Findings
		if (len(got) > 0) != testCase.want {
			t.Errorf("%s: findings = %+v, want findings = %v", testCase.name, got, testCase.want)
		}
	}
}

func TestNewSession_InvalidTestGlobsSeedEveryRun(t *testing.T) {
	t.Parallel()

	cfg := config.Defaults()
	cfg.TestGlobs = []string{"[unclosed"}
	sess := NewSession(nil, nil, testCatalog(t), cfg)

	for run := range 2 {
		got := sess.Analyze(Request{Scope: ScopeChanged}).Findings
		if len(got) != 1 || got[0].AnalyzerID != "config" || got[0].File != ".pulsarules.yaml" {
			t.Fatalf("run %d: findings = %+v, want the one config finding", run, got)
		}
	}
}

func TestNewSession_ClassifierIsFixedAtConstruction(t *testing.T) {
	t.Parallel()

	cfg := config.Defaults()
	cfg.TestGlobs = []string{"check/**"}
	sess := NewSession(nil, nil, testCatalog(t), cfg)
	sess.cfgAnalysis.TestGlobs = nil

	if !sess.classifier.IsTest("check/a.go") {
		t.Fatal("the test glob was read after construction, not at it")
	}
}

type rangeRepo struct {
	*goldenRepo
	gotRange string
}

func (repo *rangeRepo) StagedNumstat() ([]vcs.NumstatEntry, error) {
	return []vcs.NumstatEntry{{Path: "staged.go", Added: 5000}}, nil
}

func (repo *rangeRepo) RangeCommits(rng string) ([]vcs.Commit, error) {
	repo.gotRange = rng
	return []vcs.Commit{
		{
			Hash:    "abcdef1234",
			Subject: "feat: big",
			Files:   []vcs.NumstatEntry{{Path: "a.go", Added: 901}},
		},
	}, nil
}

func TestSession_EditedRunSkipsRepoReaders(t *testing.T) {
	t.Parallel()

	const body = `package demo

type Product struct {
	ID        string
	PriceMin  int
	PriceMax  int
	PriceStep int
}

func Fetch(id int) map[string]any { return nil }
`
	dir := t.TempDir()
	vcstest.Init(t, dir)
	writeFileAtDir(t, dir, "pkg/a.go", body)
	vcstest.Git(t, dir, "add", "pkg/a.go")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	status := &vcs.Status{Changes: []vcs.Change{{
		Path: "pkg/a.go", Extension: ".go", Staging: 'M', Worktree: ' ', Staged: true,
	}}}
	testCases := []struct {
		name           string
		scope          Scope
		files          FileSet
		wantFieldShape bool
		wantRepoSyntax bool
	}{
		{
			name: "edited skips repository readers", scope: ScopeCommit, files: FileSetEdited,
		},
		{
			name: "changed keeps repository readers", scope: ScopeCommit,
			files: FileSetChanged, wantFieldShape: true, wantRepoSyntax: true,
		},
		{
			name: "all keeps repository readers", scope: ScopeChanged, files: FileSetAll,
			wantFieldShape: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.Defaults()
			cfg.ApplyPreset()
			req := Request{
				Scope: testCase.scope, Status: status, Files: testCase.files, Reminders: true,
			}
			sess := NewSession(repo, nil, testCatalog(t), cfg)
			ctx := sess.load(req)
			report := sess.Analyze(req)
			assertFinding(t, report, "loose-dict", "pkg/a.go", true)
			assertFinding(t, report, "field-shape", "pkg/a.go", testCase.wantFieldShape)
			judged := report.Judged
			if got := slices.Contains(
				judged.Analyzers,
				"field-shape",
			); got != testCase.wantFieldShape {
				t.Errorf("field-shape judged = %v, want %v", got, testCase.wantFieldShape)
			}
			if !slices.Contains(judged.Analyzers, "loose-dict") ||
				!slices.Contains(judged.Files, "pkg/a.go") {
				t.Errorf("judged = %+v, want loose-dict over pkg/a.go", judged)
			}
			if (ctx.RepoSyntax != nil) != testCase.wantRepoSyntax {
				t.Fatalf(
					"RepoSyntax built = %v, want %v",
					ctx.RepoSyntax != nil, testCase.wantRepoSyntax,
				)
			}
		})
	}
}

func assertFinding(t *testing.T, report findings.Report, id, file string, want bool) {
	t.Helper()

	got := slices.ContainsFunc(report.Findings, func(hit finding.Finding) bool {
		return hit.AnalyzerID == id && hit.File == file
	})
	if got != want {
		t.Fatalf("%s on %s reported = %v, want %v: %+v", id, file, got, want, report.Findings)
	}
}

func TestSession_Analyze_RangeSelectsTheCommitsJudged(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		rng       string
		wantRange string
		wantFile  string
	}{
		{name: "no range judges the staged change", wantFile: "staged changes"},
		{
			name:      "a range judges its commits",
			rng:       "main..HEAD",
			wantRange: "main..HEAD",
			wantFile:  "abcdef1",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := &rangeRepo{goldenRepo: &goldenRepo{root: t.TempDir()}}
			sess := NewSession(repo, nil, testCatalog(t), nil)

			got := sess.Analyze(Request{Scope: ScopeCommit, Range: testCase.rng}).Findings
			var sized []finding.Finding
			for _, hit := range got {
				if hit.AnalyzerID == "commit-size" {
					sized = append(sized, hit)
				}
			}
			if len(sized) != 1 || !strings.Contains(sized[0].Message, testCase.wantFile) {
				t.Fatalf("commit-size findings = %+v, want one naming %q", sized, testCase.wantFile)
			}
			if repo.gotRange != testCase.wantRange {
				t.Fatalf("range read = %q, want %q", repo.gotRange, testCase.wantRange)
			}
		})
	}
}

func TestSession_RemindersOnlyWhenAsked(t *testing.T) {
	t.Parallel()

	const body = "package demo\n\nfunc Fetch(id int) map[string]any { return nil }\n"
	dir := t.TempDir()
	vcstest.Init(t, dir)
	writeFileAtDir(t, dir, "pkg/a.go", body)
	vcstest.Git(t, dir, "add", "pkg/a.go")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	cfg := config.Defaults()
	cfg.ApplyPreset()
	cfg.SetSeverity("loose-dict", "reminder")
	sess := NewSession(repo, nil, testCatalog(t), cfg)

	quiet := sess.Analyze(Request{Scope: ScopeFull, Files: FileSetAll})
	if slices.ContainsFunc(quiet.Findings, func(hit finding.Finding) bool {
		return hit.AnalyzerID == "loose-dict"
	}) {
		t.Fatalf("reminder appears without being asked: %+v", quiet.Findings)
	}
	asked := sess.Analyze(Request{Scope: ScopeFull, Files: FileSetAll, Reminders: true})
	found := false
	for _, hit := range asked.Findings {
		if hit.AnalyzerID == "loose-dict" {
			found = true
			if hit.Severity != finding.SeverityReminder || !hit.IsReminder {
				t.Fatalf("loose-dict = %+v, want a reminder", hit)
			}
		}
	}
	if !found {
		t.Fatalf("reminder missing when asked: %+v", asked.Findings)
	}
}

func TestSession_SDKOutsideAdapterListsPerPreset(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		preset   string
		reminder bool
		want     bool
	}{
		{name: "recommended hides the reminder", preset: config.PresetRecommended},
		{
			name:     "recommended lists when asked",
			preset:   config.PresetRecommended,
			reminder: true,
			want:     true,
		},
		{
			name:     "strict lists the reminder",
			preset:   config.PresetStrict,
			reminder: true,
			want:     true,
		},
		{
			name:     "minimal keeps the reminder",
			preset:   config.PresetMinimal,
			reminder: true,
			want:     true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			vcstest.Init(t, dir)
			writeFileAtDir(
				t,
				dir,
				"internal/orders/place.go",
				"package orders\n\nimport \"go.opentelemetry.io/otel\"\n",
			)
			vcstest.Git(t, dir, "add", "-A")
			repo, err := vcs.Open(dir)
			if err != nil {
				t.Fatalf("vcs.Open: %v", err)
			}
			cfg := config.Defaults()
			cfg.Preset = testCase.preset
			cfg.ApplyPreset()
			report := NewSession(repo, nil, testCatalog(t), cfg).Analyze(
				Request{
					Scope:     ScopeFull,
					Files:     FileSetAll,
					Reminders: testCase.reminder,
				},
			)
			var found []finding.Finding
			for _, hit := range report.Findings {
				if hit.AnalyzerID == "sdk-outside-adapter" {
					found = append(found, hit)
				}
			}
			if (len(found) > 0) != testCase.want {
				t.Fatalf(
					"sdk-outside-adapter findings = %+v, want present %v",
					found,
					testCase.want,
				)
			}
			if testCase.want &&
				(found[0].Severity != finding.SeverityReminder || !found[0].IsReminder) {
				t.Fatalf("sdk-outside-adapter = %+v, want a reminder", found[0])
			}
		})
	}
}

func TestSession_StaleDocKeepsShowingWithoutReminders(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	writeFileAtDir(t, dir, "pkg/a.go", "package demo\n")
	writeFileAtDir(t, dir, "docs/a.md", "old page\n")
	vcstest.Git(t, dir, "add", "-A")
	commitAllowEmpty(t, dir, ":seedling: feat: Seed")
	writeFileAtDir(t, dir, "pkg/a.go", "package demo\n\nvar Changed = 1\n")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	cfg := config.Defaults()
	cfg.ApplyPreset()
	cfg.SetParam("stale-doc", "owners", []any{map[string]any{
		"code": []any{"pkg/a.go"}, "docs": []any{"docs/a.md"},
	}})
	sess := NewSession(repo, nil, testCatalog(t), cfg).
		WithInstalledSkills(func(id string) bool { return id == "documentation" })
	report := sess.Analyze(Request{Scope: ScopeChanged})
	found := false
	for _, hit := range report.Findings {
		if hit.AnalyzerID == "stale-doc" && hit.IsReminder {
			found = true
		}
	}
	if !found {
		t.Fatalf("stale-doc reminder hidden without --reminders: %+v", report.Findings)
	}
}
