package governance

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/batched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntaxreport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestSessionTransformsSortAndDedupe(t *testing.T) {
	t.Parallel()

	seed := registry.Built{ID: "seed", Analyzer: stubAnalyzer{
		findings: []finding.Finding{
			{
				AnalyzerID: "seed",
				Severity:   finding.SeverityInfo,
				File:       "b.go",
				Line:       5,
				Message:    "info",
			},
			{
				AnalyzerID: "seed",
				Severity:   finding.SeverityError,
				File:       "a.go",
				Line:       10,
				Message:    "dup",
			},
			{
				AnalyzerID: "seed",
				Severity:   finding.SeverityError,
				File:       "a.go",
				Line:       10,
				Message:    "dup",
			},
			{
				AnalyzerID: "seed",
				Severity:   finding.SeverityWarning,
				File:       "c.go",
				Line:       1,
				Message:    "warn",
			},
		},
	}}
	pipe := newPipeline(nil, []registry.Built{seed}, (&Session{}).transforms())

	findings := pipe.run(&pass.Context{}, nil)

	if len(findings) != 3 {
		t.Fatalf("expected 3 findings after dedup, got %d: %+v", len(findings), findings)
	}

	wantOrder := []findingPlace{
		{finding.SeverityError, "a.go", 10},
		{finding.SeverityWarning, "c.go", 1},
		{finding.SeverityInfo, "b.go", 5},
	}
	for idx, want := range wantOrder {
		got := findingPlace{
			severity: findings[idx].Severity, file: findings[idx].File, line: findings[idx].Line,
		}
		if got != want {
			t.Fatalf("findings[%d] = %+v, want %+v", idx, got, want)
		}
	}
}

type findingPlace struct {
	severity finding.Severity
	file     string
	line     int
}

type catalogScope struct {
	ID    string `json:"id"`
	Scope string `json:"scope"`
}

func scopeRank(scope string) int {
	return slices.Index([]string{"commit", "changed", "full", "history"}, scope)
}

func goldenIDsFor(t *testing.T, scope string) []string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("registry", "testdata", "catalog.golden.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var ids []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(body)), "\n") {
		var entry catalogScope
		if err = json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("decode golden line %q: %v", line, err)
		}
		if scopeRank(entry.Scope) <= scopeRank(scope) {
			ids = append(ids, entry.ID)
		}
	}
	return ids
}

func TestMaxGateFor_ReproducesScopeMembership(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		scope Scope
	}{
		{name: "full", scope: ScopeFull},
		{name: "commit", scope: ScopeCommit},
		{name: "changed", scope: ScopeChanged},
		{name: "history", scope: ScopeHistory},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			gate := maxGateFor(Request{Scope: testCase.scope})
			built := registry.Analyzers(registry.Deps{Emoji: testCatalog(t)}, gate)
			got := make([]string, len(built))
			for idx, analyzer := range built {
				got[idx] = analyzer.ID
			}
			if want := goldenIDsFor(t, gate.Scope()); !slices.Equal(got, want) {
				t.Fatalf("ids = %v, want %v", got, want)
			}
		})
	}
}

func TestDefaultProviders(t *testing.T) {
	t.Parallel()

	var got []language.ID
	for _, provider := range defaultProviders() {
		got = append(got, provider.Languages()...)
	}
	want := syntaxreport.Languages()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("provider languages = %v, syntaxreport.Languages() = %v", got, want)
	}
}

func TestSession_TypeScriptChildParser(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		wantID string
	}{
		{
			name: "single letter parameter is analysed", path: "src/a.ts",
			source: "export function run(q: number): number {\n\treturn q;\n}\n",
			wantID: "single-letter-name",
		},
		{
			name: "broken file is reported once", path: "src/broken.ts",
			source: "export function (\n", wantID: "typescript-syntax/unparsed",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFileAtDir(t, dir, testCase.path, testCase.source)
			findings, _ := analyzeTestClassifierRepo(t, dir, classifierRun{fileSet: FileSetAll})
			var got []string
			for _, hit := range findings {
				wanted := hit.AnalyzerID == testCase.wantID ||
					strings.HasSuffix(hit.AnalyzerID, "/unparsed")
				if hit.File == testCase.path && wanted {
					got = append(got, hit.AnalyzerID)
				}
			}
			if !slices.Equal(got, []string{testCase.wantID}) {
				t.Fatalf("findings for %s = %v, want [%s]", testCase.path, got, testCase.wantID)
			}
		})
	}
}

func TestSession_PythonChildParser(t *testing.T) {
	t.Parallel()

	branches := strings.Repeat("    if flag:\n        total += 1\n", 16)
	testCases := []struct {
		name   string
		source string
		wantID string
	}{
		{
			name: "branchy function is analysed", wantID: "complexity",
			source: "def run(flag):\n    total = 0\n" + branches + "    return total\n",
		},
		{
			name: "syntax error stays partial", wantID: "python-syntax/partial",
			source: "def ok():\n    return 1\n\ndef broken(:\n    pass\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFileAtDir(t, dir, "pkg/mod.py", testCase.source)
			findings, _ := analyzeTestClassifierRepo(t, dir, classifierRun{fileSet: FileSetAll})
			var got []string
			for _, hit := range findings {
				if hit.File == "pkg/mod.py" && hit.AnalyzerID == testCase.wantID {
					got = append(got, hit.AnalyzerID)
				}
			}
			if !slices.Equal(got, []string{testCase.wantID}) {
				t.Fatalf("findings for mod.py = %v, want [%s]", got, testCase.wantID)
			}
		})
	}
}

func TestSession_RustChildParser(t *testing.T) {
	t.Parallel()

	branches := strings.Repeat("    if flag {}\n", 16)
	long := strings.Repeat("    step();\n", 81)
	testCases := []struct {
		name    string
		source  string
		wantID  string
		wantMsg []string
	}{
		{
			name: "branchy function is analysed", wantID: "complexity",
			source:  "fn run(flag: bool) {\n" + branches + "}\n",
			wantMsg: []string{"run has cyclomatic complexity 17, max 15"},
		},
		{
			name: "a long function and a long list", wantID: "complexity",
			source: "fn run(a: u8, b: u8, c: u8, d: u8, e: u8, f: u8) {\n" + long + "}\n",
			wantMsg: []string{
				"run is 83 lines, max 80", "run has 6 parameters, max 5",
			},
		},
		{
			name: "test code is quiet", wantID: "complexity",
			source: "#[cfg(test)]\nmod tests {\n    fn run() {\n" + long + "    }\n}\n",
		},
		{
			name: "syntax error stays partial", wantID: "rust-syntax/partial",
			source:  "fn a() {}\nfn b(: {}\nfn c() {}\n",
			wantMsg: []string{"src/lib.rs was parsed partially: 1 functions skipped in 1 regions"},
		},
		{
			name: "oversize file is said", wantID: "rust-syntax/unparsed",
			source: "// " + strings.Repeat("x", 1<<20) + "\n",
			wantMsg: []string{
				"src/lib.rs was not analysed: skipped: 1048580 bytes is over the 1048576 byte limit",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFileAtDir(t, dir, "src/lib.rs", testCase.source)
			findings, _ := analyzeTestClassifierRepo(t, dir, classifierRun{fileSet: FileSetAll})
			var got []string
			for _, hit := range findings {
				if hit.File == "src/lib.rs" && hit.AnalyzerID == testCase.wantID {
					got = append(got, hit.Message)
				}
			}
			if !slices.Equal(got, testCase.wantMsg) {
				t.Fatalf("%s findings = %q, want %q", testCase.wantID, got, testCase.wantMsg)
			}
		})
	}
}

func TestSession_BatchBudgetKeepsFindings(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"go.mod":      "module app\n\ngo 1.25\n",
		"a/a.go":      "package a\n\nimport \"app/errs\"\n\nvar ErrMissing = errs.Build(\"x\")\n",
		"a/b.go":      "package a\n\nvar registry = map[string]int{}\n",
		"errs/e.go":   "package errs\n\nfunc Build(msg string) error { return nil }\n",
		"other/o.go":  "package other\n\nfunc Run(isOn bool) {\n\tif isOn {\n\t}\n}\n",
		"other/p.go":  "package other\n\nfunc use() { Run(true) }\n",
		"other2/q.go": "package other2\n\ntype A interface{ F() }\n\ntype B interface{ G() }\n",
	}
	dir := t.TempDir()
	vcstest.Init(t, dir)
	for name, content := range files {
		writeFileAtDir(t, dir, name, content)
	}
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}

	testCases := []struct {
		name   string
		budget uint64
	}{
		{name: "one directory a batch"},
		{name: "a few directories a batch", budget: 100},
	}
	findings := func(t *testing.T, budget uint64) string {
		t.Helper()
		sess := NewSession(repo, nil, testCatalog(t), nil)
		sess.providers = func() []syntax.Provider {
			return []syntax.Provider{batched.New(budget)}
		}
		report := sess.Analyze(Request{Scope: ScopeFull, Files: FileSetAll})
		lines := make([]string, 0, len(report.Findings))
		for _, hit := range report.Findings {
			lines = append(
				lines, fmt.Sprintf("%s %s:%d %s", hit.AnalyzerID, hit.File, hit.Line, hit.Message),
			)
		}
		return strings.Join(lines, "\n")
	}
	want := findings(t, 1<<30)
	for _, analyzer := range []string{"ungrouped-interfaces", "package-level-var", "flag-parameter"} {
		if !strings.Contains(want, analyzer) {
			t.Fatalf("fixture reaches no %s finding:\n%s", analyzer, want)
		}
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := findings(t, testCase.budget); got != want {
				t.Fatalf("findings =\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestPresentIn(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root enters a directory with no permission")
	}

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "locked.dart"), nil, 0o000); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "chart.js"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink("nowhere", filepath.Join(root, "dangling.dart")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if err := os.Symlink("locked.dart", filepath.Join(root, "link.dart")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	closed := filepath.Join(root, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	lock(t, closed)

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{name: "a link to a file that does not open is not", path: "link.dart"},
		{name: "a file in a closed directory is there", path: "closed/a.dart", want: true},
		{
			name: "a path that leaves the root is not",
			path: "../" + filepath.Base(root) + "/locked.dart",
		},
		{name: "a file with no read permission is there", path: "locked.dart", want: true},
		{name: "a removed file is not", path: "gone.dart"},
		{name: "a directory named like a file is not", path: "chart.js"},
		{name: "a dangling link is not", path: "dangling.dart"},
		{name: "a path under a file is not", path: "locked.dart/x.dart"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := presentIn(root)(testCase.path); got != testCase.want {
				t.Errorf("presentIn(%q) = %t, want %t", testCase.path, got, testCase.want)
			}
		})
	}
}
