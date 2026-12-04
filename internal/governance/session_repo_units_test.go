package governance

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func repoUnitsSession(t *testing.T, scope Scope) (*recordingProvider, *Session, Request) {
	t.Helper()

	dir := t.TempDir()
	gitInitRepo(t, dir)
	for _, name := range []string{"kept.go", "fresh.go", "kept.dart", "kept.txt", "kept_test.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package x\n"), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	runGitAt(t, dir, "add", "kept.go", "kept.dart", "kept.txt", "kept_test.go")
	runGitAt(t, dir, "commit", "-q", "-m", "seed")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	recorder := &recordingProvider{}
	sess := NewSession(repo, nil, testCatalog(t), nil)
	sess.providers = func(*astcache.Cache) []syntax.Provider { return []syntax.Provider{recorder} }
	return recorder, sess, Request{Scope: scope}
}

func TestSession_Load_RepoUnitsCoverTheWholeRepo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		scope       Scope
		wantChanged []string
	}{
		{"changed scope", ScopeChanged, []string{"fresh.go"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			recorder, sess, req := repoUnitsSession(t, testCase.scope)
			ctx := sess.load(req)
			if _, found := ctx.Syntax.Get("fresh.go"); !found {
				t.Fatal("changed cache lost the changed file")
			}
			if len(recorder.sources) != len(testCase.wantChanged) {
				t.Fatalf("changed sources = %v, want %v", recorder.sources, testCase.wantChanged)
			}
			var got []string
			for file := range ctx.RepoUnits(0) {
				got = append(got, file.Path)
			}
			if want := []string{"fresh.go", "kept.dart", "kept.go"}; !slices.Equal(got, want) {
				t.Fatalf("RepoUnits paths = %v, want %v", got, want)
			}
		})
	}
}
