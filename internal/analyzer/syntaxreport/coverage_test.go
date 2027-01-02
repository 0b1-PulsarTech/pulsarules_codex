package syntaxreport

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type fixtureFront struct {
	caps    syntax.Caps
	partial []syntax.Span
}

func (fixtureFront) Languages() []language.ID {
	return []language.ID{language.Go, language.TypeScript, language.Python, language.SQL}
}

func (front fixtureFront) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, source := range corpus.Sources {
		files[source.Path] = &syntax.File{
			Path:     source.Path,
			Language: language.ForExtension(filepath.Ext(source.Path)).ID,
			Front:    "fixture-front",
			Caps:     front.caps,
			Partial:  front.partial,
			Functions: []syntax.Function{
				{Name: "a", Line: 1, BodyEnd: 3},
				{Name: "b", Line: 5, BodyEnd: 9},
			},
		}
	}
	return files, nil
}

func coverageContext(front fixtureFront, paths []string) *pass.Context {
	ctx := &pass.Context{}
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		ctx.ChangedFiles = append(ctx.ChangedFiles, pass.FileChange{Path: path})
		sources = append(sources, syntax.Source{Path: path})
	}
	read := func(string) ([]byte, bool) { return nil, true }
	ctx.Syntax = syntax.NewCache(
		[]syntax.Provider{front}, syntax.Corpus{Sources: sources, Read: read})
	return ctx
}

func TestAnalyzer_Uncovered(t *testing.T) {
	t.Parallel()

	needs := []Need{
		{ID: "doc-comment", Caps: syntax.CapDocs},
		{ID: "single-letter-name", Caps: syntax.CapNames},
		{ID: "no-needs"},
	}
	reported := finding.SeverityInfo
	testCases := []struct {
		name  string
		caps  syntax.Caps
		paths []string
		lang  language.ID
		want  []row
	}{
		{
			name: "front end without the cap is reported once per analyzer",
			caps: syntax.CapNames, paths: []string{"a.ts", "b.ts"}, lang: language.TypeScript,
			want: []row{{
				ID: "typescript-syntax/uncovered", Severity: reported,
				Message: "doc-comment is not covered for 2 typescript files: " +
					"fixture-front lacks docs",
			}},
		},
		{
			name: "two analyzers uncovered give two findings in id order",
			caps: syntax.CapFunctions, paths: []string{"a.ts"}, lang: language.TypeScript,
			want: []row{
				{
					ID: "typescript-syntax/uncovered", Severity: reported,
					Message: "doc-comment is not covered for 1 typescript files: " +
						"fixture-front lacks docs",
				},
				{
					ID: "typescript-syntax/uncovered", Severity: reported,
					Message: "single-letter-name is not covered for 1 typescript files: " +
						"fixture-front lacks names",
				},
			},
		},
		{
			name:  "full coverage is silent",
			caps:  syntax.CapDocs | syntax.CapNames,
			paths: []string{"a.ts"},
			lang:  language.TypeScript,
		},
		{
			name: "other language is not this analyzer's business",
			caps: 0, paths: []string{"a.go"}, lang: language.TypeScript,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := coverageContext(fixtureFront{caps: testCase.caps}, testCase.paths)
			got := summarise(NewAnalyzer(testCase.lang, needs).Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Partial(t *testing.T) {
	t.Parallel()

	reported := finding.SeverityInfo
	testCases := []struct {
		name    string
		partial []syntax.Span
		want    []row
	}{
		{name: "whole parse is silent"},
		{
			name:    "functions overlapping a region are counted",
			partial: []syntax.Span{{Line: 6, EndLine: 7}},
			want: []row{{
				ID: "go-syntax/partial", Severity: reported, File: "a.go", Line: 6,
				Message: "a.go was parsed partially: 1 functions skipped in 1 regions",
			}},
		},
		{
			name:    "a region between functions skips none",
			partial: []syntax.Span{{Line: 4, EndLine: 4}},
			want: []row{{
				ID: "go-syntax/partial", Severity: reported, File: "a.go", Line: 4,
				Message: "a.go was parsed partially: 0 functions skipped in 1 regions",
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			front := fixtureFront{caps: syntax.CapFunctions, partial: testCase.partial}
			got := summarise(
				NewAnalyzer(language.Go, nil).Analyze(coverageContext(front, []string{"a.go"})),
			)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestNeedsOf(t *testing.T) {
	t.Parallel()

	descriptors := []pass.Descriptor{
		{ID: "zeta", Needs: syntax.CapNames},
		{ID: "plain"},
		{ID: "alpha", Needs: syntax.CapDocs},
	}
	want := []Need{
		{ID: "alpha", Caps: syntax.CapDocs},
		{ID: "zeta", Caps: syntax.CapNames, Languages: []language.ID{language.Dart}},
	}
	descriptors[0].Languages = []language.ID{language.Dart}
	got := NeedsOf(descriptors)
	if !slices.EqualFunc(got, want, sameNeed) {
		t.Fatalf("NeedsOf() = %+v, want %+v", got, want)
	}
}

func TestAnalyzer_Uncovered_Scope(t *testing.T) {
	t.Parallel()

	dartOnly := Need{
		ID: "dart-only", Caps: syntax.CapImports, Languages: []language.ID{language.Dart},
	}
	tsOnly := Need{
		ID: "ts-only", Caps: syntax.CapImports, Languages: []language.ID{language.TypeScript},
	}
	everywhere := Need{ID: "everywhere", Caps: syntax.CapImports}
	testCases := []struct {
		name     string
		needs    []Need
		disabled []string
		want     []row
	}{
		{name: "dart only analyzer is silent for typescript", needs: []Need{dartOnly}},
		{
			name: "analyzer scoped to the language is reported", needs: []Need{tsOnly},
			want: []row{{
				ID: "typescript-syntax/uncovered", Severity: finding.SeverityInfo,
				Message: "ts-only is not covered for 1 typescript files: " +
					"fixture-front lacks imports",
			}},
		},
		{
			name: "unscoped analyzer applies to every language", needs: []Need{everywhere},
			want: []row{{
				ID: "typescript-syntax/uncovered", Severity: finding.SeverityInfo,
				Message: "everywhere is not covered for 1 typescript files: " +
					"fixture-front lacks imports",
			}},
		},
		{
			name: "disabled analyzer is not counted", needs: []Need{everywhere},
			disabled: []string{"everywhere"},
		},
		{
			name: "enabled neighbour still reported", needs: []Need{everywhere, tsOnly},
			disabled: []string{"everywhere"},
			want: []row{{
				ID: "typescript-syntax/uncovered", Severity: finding.SeverityInfo,
				Message: "ts-only is not covered for 1 typescript files: " +
					"fixture-front lacks imports",
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := coverageContext(fixtureFront{}, []string{"a.ts"})
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{}}
			for _, id := range testCase.disabled {
				ctx.Config.Analyzers[id] = pass.AnalyzerConfig{Enabled: false}
			}
			got := summarise(NewAnalyzer(language.TypeScript, testCase.needs).Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Uncovered_DecidesNoVerdict(t *testing.T) {
	t.Parallel()

	needs := []Need{{ID: "doc-comment", Caps: syntax.CapDocs}}
	ctx := coverageContext(fixtureFront{}, []string{"a.ts"})
	hits := NewAnalyzer(language.TypeScript, needs).Analyze(ctx)
	if len(hits) != 1 || hits[0].IsJudged() {
		t.Fatalf("Analyze() = %+v, want one finding that is not judged", hits)
	}
}

func TestAnalyzer_Partial_HintHoldsForValidSource(t *testing.T) {
	t.Parallel()

	front := fixtureFront{caps: syntax.CapFunctions, partial: []syntax.Span{{Line: 3, EndLine: 3}}}
	hits := NewAnalyzer(language.Go, nil).Analyze(coverageContext(front, []string{"a.go"}))
	want := "fix the file if it does not compile; " +
		"if it does, this is a reader limit the config may accept"
	if len(hits) != 1 || hits[0].Suggestion != want {
		t.Fatalf("Analyze() = %+v, want one finding suggesting %q", hits, want)
	}
}

func TestLanguages_IncludesPython(t *testing.T) {
	t.Parallel()

	if !slices.Contains(Languages(), language.Python) {
		t.Fatalf("Languages() = %v, want python among them", Languages())
	}
	front := fixtureFront{}
	needs := []Need{{ID: "doc-comment", Caps: syntax.CapDocs}}
	got := summarise(
		NewAnalyzer(language.Python, needs).Analyze(coverageContext(front, []string{"a.py"})),
	)
	want := []row{{
		ID: "python-syntax/uncovered", Severity: finding.SeverityInfo,
		Message: "doc-comment is not covered for 1 python files: fixture-front lacks docs",
	}}
	if !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %+v, want %+v", got, want)
	}
}

func TestAnalyzer_Uncovered_SQL(t *testing.T) {
	t.Parallel()

	everywhere := Need{ID: "everywhere", Caps: syntax.CapImports}
	sqlOnly := Need{ID: "sql-only", Caps: syntax.CapImports, Languages: []language.ID{language.SQL}}
	testCases := []struct {
		name  string
		needs []Need
		want  []row
	}{
		{name: "unscoped analyzer does not reach sql", needs: []Need{everywhere}},
		{
			name: "analyzer naming sql is reported", needs: []Need{everywhere, sqlOnly},
			want: []row{{
				ID: "sql-syntax/uncovered", Severity: finding.SeverityInfo,
				Message: "sql-only is not covered for 1 sql files: fixture-front lacks imports",
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := coverageContext(fixtureFront{}, []string{"schema/a.sql"})
			got := summarise(NewAnalyzer(language.SQL, testCase.needs).Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func sameNeed(left, right Need) bool {
	return left.ID == right.ID && left.Caps == right.Caps &&
		slices.Equal(left.Languages, right.Languages)
}
