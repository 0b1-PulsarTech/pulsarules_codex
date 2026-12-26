package governance

import (
	"context"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type pathSyntaxProvider struct {
	sources []syntax.Source
}

func (*pathSyntaxProvider) Languages() []language.ID {
	return []language.ID{language.TypeScript, language.JavaScript, language.Svelte}
}

func (provider *pathSyntaxProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	provider.sources = append(provider.sources, corpus.Sources...)
	files := make(map[string]*syntax.File, len(corpus.Sources))
	for _, source := range corpus.Sources {
		files[source.Path] = &syntax.File{
			Path: source.Path, Language: language.JavaScript,
			Caps: syntax.CapFunctions | syntax.CapNames,
		}
	}
	return files, nil
}

func TestSession_PathSyntaxReadsATestFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	const homePath = "web/test/harness/wait.mjs"
	writeFileAtDir(t, dir, homePath, "export function waitFor() {}\n")
	writeFileAtDir(t, dir, "src/app.mjs", "export const value = 1;\n")
	vcstest.Git(t, dir, "add", homePath, "src/app.mjs")
	commitAllowEmpty(t, dir, ":seedling: feat: Seed")
	stageModify(t, dir, "src/app.mjs", "export const value = 2;\n")

	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	provider := &pathSyntaxProvider{}
	sess := NewSession(repo, nil, testCatalog(t), nil)
	sess.providers = func() []syntax.Provider { return []syntax.Provider{provider} }
	ctx := sess.load(Request{Scope: ScopeCommit, Origin: OriginHook})

	if ctx.PathSyntax == nil {
		t.Fatal("PathSyntax is nil")
	}
	file, ok := ctx.PathSyntax([]string{homePath}).Get(homePath)
	if !ok || file.Path != homePath {
		t.Fatalf("PathSyntax.Get(%q) = %+v, %v; want %q", homePath, file, ok, homePath)
	}
	if len(provider.sources) != 1 || provider.sources[0].Path != homePath ||
		!provider.sources[0].IsTest {
		t.Fatalf("path syntax sources = %+v, want %q as a test file", provider.sources, homePath)
	}
}
