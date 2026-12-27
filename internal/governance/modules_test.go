package governance

import (
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/branch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestModuleProviderScopesReadAndWalk(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"a/x.go": "a", "b/y.go": "b", "b/nested/z.go": "z", "b/sub/w.go": "w", "go.work": "use",
	}
	scope := pass.ModuleScope{Selected: []string{"b"}, Others: []string{"a", "b/sub"}}
	provider := moduleProvider{scope: scope, next: moduleTestProvider{files: files}}
	if _, ok := provider.Read("a/x.go"); ok {
		t.Fatal("Read outside selected module succeeded")
	}
	if _, ok := provider.Read("b/sub/w.go"); ok {
		t.Fatal("Read of a nested unselected module succeeded")
	}
	if got, ok := provider.Read("go.work"); !ok || string(got) != "use" {
		t.Fatalf("Read root file = %q, %v", got, ok)
	}
	if got, ok := provider.Read("b/y.go"); !ok || string(got) != "b" {
		t.Fatalf("Read selected module = %q, %v", got, ok)
	}
	var walked []string
	provider.Walk(func(path, _ string) bool {
		walked = append(walked, path)
		return true
	})
	slices.Sort(walked)
	if want := []string{"b/nested/z.go", "b/y.go"}; !reflect.DeepEqual(walked, want) {
		t.Errorf("Walk = %v, want %v", walked, want)
	}
}

func TestOutsideModules(t *testing.T) {
	t.Parallel()

	hits := []finding.Finding{
		{AnalyzerID: "kept", File: "b/y.go"},
		{AnalyzerID: "dropped", File: "a/x.go"},
		{AnalyzerID: "nested", File: "b/sub/w.go"},
		{AnalyzerID: "root", File: "go.work"},
		{AnalyzerID: "commit"},
		{AnalyzerID: "build", File: "a/x.go", IsBuildError: true},
	}
	testCases := []struct {
		name  string
		scope ModuleScope
		want  []string
	}{
		{
			name: "no selection keeps every finding",
			want: []string{"kept", "dropped", "nested", "root", "commit", "build"},
		},
		{
			name:  "selection drops other modules only",
			scope: ModuleScope{Selected: []string{"b"}, Others: []string{"a", "b/sub"}},
			want:  []string{"kept", "root", "commit", "build"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, hit := range outsideModules(slices.Clone(hits), testCase.scope) {
				got = append(got, hit.AnalyzerID)
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("outsideModules = %v, want %v", got, testCase.want)
			}
		})
	}
}

type moduleTestProvider struct{ files map[string]string }

func (provider moduleTestProvider) Read(path string) ([]byte, bool) {
	content, ok := provider.files[path]
	return []byte(content), ok
}

func (provider moduleTestProvider) Walk(fn func(path string, ext string) bool) {
	for path := range provider.files {
		if !fn(path, ".go") {
			return
		}
	}
}

var _ source.Provider = moduleTestProvider{}

func TestSession_ModuleRunSkipsBranchName(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	commitAllowEmpty(t, dir, ":tada: feat: Start")
	vcstest.Git(t, dir, "checkout", "-q", "-b", "acme/x")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	testCases := []struct {
		name    string
		modules ModuleScope
		want    bool
	}{
		{name: "whole repository judges the branch", want: true},
		{
			name:    "module run leaves the branch to the full gate",
			modules: ModuleScope{Selected: []string{"a"}, Others: []string{"b"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			report := NewSession(repo, nil, testCatalog(t), nil).
				Analyze(Request{Scope: ScopeFull, Modules: testCase.modules})
			got := slices.ContainsFunc(report.Findings, func(hit finding.Finding) bool {
				return hit.AnalyzerID == branch.ID
			})
			if got != testCase.want {
				t.Fatalf(
					"branch-name reported = %v, want %v: %+v",
					got,
					testCase.want,
					report.Findings,
				)
			}
		})
	}
}
