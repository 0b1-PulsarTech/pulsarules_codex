package governance

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type bothProvider struct{ dartCalls [][]string }

func (*bothProvider) Languages() []language.ID {
	return []language.ID{language.Go, language.Dart}
}

func (provider *bothProvider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	var dart []string
	for _, source := range corpus.Sources {
		id := language.ForExtension(language.Extension(source.Path)).ID
		files[source.Path] = &syntax.File{Path: source.Path, Language: id}
		if id == language.Dart {
			dart = append(dart, source.Path)
		}
	}
	if len(dart) > 0 {
		provider.dartCalls = append(provider.dartCalls, dart)
		if err := ctx.Err(); err != nil {
			return files, err
		}
	}
	return files, nil
}

func TestSession_Load_RepoUnitsBudget(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		budget      time.Duration
		wantPaths   []string
		wantPartial bool
	}{
		{"budget held", time.Hour, []string{"fresh.go", "kept.dart", "kept.go"}, false},
		{"budget expired keeps Go whole", -time.Second, []string{"fresh.go", "kept.go"}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, sess, req := repoUnitsSession(t, ScopeChanged)
			provider := &bothProvider{}
			sess.providers = func(*astcache.Cache) []syntax.Provider {
				return []syntax.Provider{provider}
			}
			sess.repoBudget = testCase.budget
			ctx := sess.load(req)
			var got []string
			for file := range ctx.RepoUnits(0) {
				got = append(got, file.Path)
			}
			if !slices.Equal(got, testCase.wantPaths) {
				t.Fatalf("RepoUnits paths = %v, want %v", got, testCase.wantPaths)
			}
			if ctx.RepoUnitsPartial() != testCase.wantPartial {
				t.Fatalf(
					"RepoUnitsPartial = %v, want %v",
					ctx.RepoUnitsPartial(),
					testCase.wantPartial,
				)
			}
		})
	}
}

func TestSession_Load_SummarisesEachFileOnce(t *testing.T) {
	t.Parallel()

	recorder, sess, req := repoUnitsSession(t, ScopeChanged)
	ctx := sess.load(req)
	if _, found := ctx.Syntax.Get("fresh.go"); !found {
		t.Fatal("changed cache lost the changed file")
	}
	for range ctx.RepoUnits(0) {
	}
	seen := map[string]int{}
	for _, source := range recorder.sources {
		seen[source.Path]++
	}
	for path, count := range seen {
		if count != 1 {
			t.Fatalf("%s summarised %d times, want once", path, count)
		}
	}
}

func TestSession_Load_CarriesTheRequestOrigin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		origin Origin
	}{
		{"cli", OriginCLI},
		{"hook", OriginHook},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, sess, req := repoUnitsSession(t, ScopeChanged)
			req.Origin = testCase.origin
			if got := sess.load(req).Origin; got != testCase.origin {
				t.Fatalf("Origin = %v, want %v", got, testCase.origin)
			}
		})
	}
}
