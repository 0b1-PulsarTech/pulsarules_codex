package registry

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntaxreport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestSyntaxNeeds(t *testing.T) {
	t.Parallel()

	got := syntaxNeeds(specs())
	if want := wantNeeds(); !slices.EqualFunc(got, want, sameNeed) {
		t.Fatalf("syntaxNeeds() = %+v, want %+v", got, want)
	}
}

func wantNeeds() []syntaxreport.Need {
	needs := append(wantNeedsToForbidden(), wantNeedsFromGit()...)
	return append(needs, wantNeedsFromSecret()...)
}

func wantNeedsToForbidden() []syntaxreport.Need {
	exitLangs := []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
	return []syntaxreport.Need{
		{ID: "arch-boundary", Caps: syntax.CapImports, Languages: importGraphLangs()},
		{ID: "big-comment", Caps: syntax.CapComments},
		{
			ID: "body-header-comment",
			Caps: syntax.CapComments | syntax.CapFirstStatement | syntax.CapClosures |
				syntax.CapTestFuncs,
			Languages: []language.ID{
				language.Go, language.Dart, language.Python, language.TypeScript,
				language.JavaScript, language.Svelte,
			},
		},
		{ID: "cli-exit-code", Caps: syntax.CapCalls, Languages: exitLangs},
		{
			ID:   "complexity",
			Caps: syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags,
		},
		{
			ID:   "context-discipline",
			Caps: syntax.CapCalls | syntax.CapFields | syntax.CapFunctions,
			Languages: []language.ID{
				language.TypeScript, language.JavaScript, language.Svelte, language.Dart,
				language.Python,
			},
		},
		{ID: "control-flow", Caps: syntax.CapBlocks},
		{ID: "cross-package-src", Caps: syntax.CapImports, Languages: importGraphLangs()},
		{ID: "doc-comment", Caps: syntax.CapDocs},
		{
			ID: "error-flow", Caps: syntax.CapThrows,
			Languages: []language.ID{
				language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
				language.Python,
			},
		},
		{ID: "field-chain-compare", Caps: syntax.CapComparisons, Languages: declLangs()},
		{
			ID: "file-role", Caps: syntax.CapNames | syntax.CapDeclarations,
			Languages: []language.ID{
				language.Dart, language.TypeScript, language.JavaScript, language.Python,
			},
		},
		{ID: "forbidden-import", Caps: syntax.CapImports},
		{ID: "forbidden-token", Caps: syntax.CapNames},
	}
}

func wantNeedsFromGit() []syntaxreport.Need {
	dart := []language.ID{language.Dart}
	golang := []language.ID{language.Go}
	exitLangs := []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
	return []syntaxreport.Need{
		{
			ID: "git-init-without-branch", Caps: syntax.CapCalls,
			Languages: allLangs(),
		},
		{ID: "grpc-unknown-code", Caps: syntax.CapRefs, Languages: exitLangs},
		{ID: "history-narration", Caps: syntax.CapComments},
		{ID: "import-cycle", Caps: syntax.CapImports, Languages: importGraphLangs()},
		{ID: "import-groups", Caps: syntax.CapImports},
		{ID: "magic-number", Caps: syntax.CapNumbers},
		{ID: "missing-test-mirror", Caps: syntax.CapFunctions, Languages: dart},
		{
			ID: "named-returns", Caps: syntax.CapResults,
			Languages: []language.ID{
				language.Dart, language.Python, language.TypeScript, language.JavaScript,
				language.Svelte,
			},
		},
		{
			ID:   "naming",
			Caps: syntax.CapNames | syntax.CapNameRoles | syntax.CapTypeDerived,
			Languages: []language.ID{
				language.Go, language.Dart, language.TypeScript, language.JavaScript,
				language.Svelte, language.Python,
			},
		},
		{ID: "nolint-reason", Caps: syntax.CapComments},
		{ID: "observer-fanout-send", Caps: syntax.CapSends, Languages: golang},
		{
			ID: "observer-subscription", Caps: syntax.CapCalls | syntax.CapFunctions,
			Languages: exitLangs,
		},
		{
			ID: "package-level-var", Caps: syntax.CapDeclarations | syntax.CapComments,
			Languages: declLangs(),
		},
		{ID: "pprof-labels", Caps: syntax.CapCalls, Languages: golang},
	}
}

func wantNeedsFromSecret() []syntaxreport.Need {
	return []syntaxreport.Need{
		{
			ID: "secret-log", Caps: syntax.CapCalls | syntax.CapRefs,
			Languages: allLangs(),
		},
		{ID: "shadowing", Caps: syntax.CapScopes, Languages: declLangs()},
		{ID: "simplification-path", Caps: syntax.CapComments},
		{ID: "single-letter-name", Caps: syntax.CapNames},
		{ID: "single-use-declaration", Caps: syntax.CapDeclarations, Languages: declLangs()},
		{
			ID: "test-comment", Caps: syntax.CapTestFuncs | syntax.CapComments,
			Languages: []language.ID{
				language.Go, language.Python, language.TypeScript, language.JavaScript,
				language.Dart,
			},
		},
		{
			ID:        "time-discipline",
			Caps:      syntax.CapCalls | syntax.CapFields | syntax.CapFunctions | syntax.CapImports,
			Languages: allLangs(),
		},
		{
			ID: "too-many-results", Caps: syntax.CapResults,
			Languages: allLangs(),
		},
		{ID: "top-of-file", Caps: syntax.CapComments},
		{
			ID: "type-name-collision", Caps: syntax.CapNames,
			Languages: []language.ID{
				language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
				language.Python,
			},
		},
		{
			ID: "variadic-index", Caps: syntax.CapRest | syntax.CapClosures,
			Languages: []language.ID{
				language.Go, language.Python, language.TypeScript, language.JavaScript,
				language.Svelte,
			},
		},
	}
}

func allLangs() []language.ID {
	return []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
}

func declLangs() []language.ID {
	return []language.ID{
		language.Dart, language.TypeScript, language.JavaScript, language.Svelte, language.Python,
	}
}

func importGraphLangs() []language.ID {
	return []language.ID{
		language.Python, language.TypeScript, language.JavaScript, language.Svelte, language.Dart,
	}
}

func sameNeed(left, right syntaxreport.Need) bool {
	return left.ID == right.ID && left.Caps == right.Caps &&
		slices.Equal(left.Languages, right.Languages)
}
