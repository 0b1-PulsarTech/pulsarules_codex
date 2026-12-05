package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntaxreport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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

			gate := maxGateFor(testCase.scope)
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
	for _, provider := range defaultProviders(astcache.New()) {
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
