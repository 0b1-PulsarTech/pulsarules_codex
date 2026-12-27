package clone

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type irUnit struct {
	path, name, hash string
	lang             language.ID
	statements       int
	parseError       string
}

type irProvider struct{ units []irUnit }

func (irProvider) Languages() []language.ID {
	return []language.ID{language.Go, language.Python}
}

func (provider irProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, unit := range provider.units {
		file := files[unit.path]
		if file == nil {
			file = &syntax.File{
				Path: unit.path, Language: unit.lang, ParseError: unit.parseError,
				Caps: syntax.CapFunctions | syntax.CapFingerprint | syntax.CapNames |
					syntax.CapImports | syntax.CapComments,
			}
			files[unit.path] = file
		}
		file.Functions = append(file.Functions, syntax.Function{
			Name: unit.name, Kind: syntax.FuncFunction, TopLevel: true, Line: 7,
			BodyEnd: 7, Statements: unit.statements, Fingerprint: unit.hash,
		})
	}
	return files, nil
}

func irContext(units []irUnit) *pass.Context {
	contents := map[string]string{}
	sources := make([]syntax.Source, 0, len(units))
	for _, unit := range units {
		contents[unit.path] = "\n\n\n\n\n\none two three four five six seven eight\n"
		sources = append(sources, syntax.Source{Path: unit.path})
	}
	cache := syntax.NewCache([]syntax.Provider{irProvider{units: units}}, syntax.Corpus{
		Sources: sources,
		Read:    func(path string) ([]byte, bool) { return []byte(contents[path]), true },
	})
	return &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapOf(contents), "", source.SkipSet{}),
		TestClassifier: testfile.Defaults(),
		RepoSyntax:     func() *syntax.Cache { return cache },
	}
}

func irRows(ctx *pass.Context) []string {
	found := NewAnalyzer().Analyze(ctx)
	rows := make([]string, 0, len(found))
	for _, item := range found {
		rows = append(rows, fmt.Sprintf("%s:%d:%s", item.File, item.Line, item.Message))
	}
	return rows
}

func copiesOf(lang language.ID, name, ext string, statements int, dirs ...string) []irUnit {
	units := make([]irUnit, 0, len(dirs))
	for _, dir := range dirs {
		units = append(units, irUnit{
			path: dir + "/" + dir + ext, name: name, hash: "h-" + name, lang: lang,
			statements: statements,
		})
	}
	return units
}

func threeOf(lang language.ID, name, ext string) []irUnit {
	return copiesOf(lang, name, ext, 5, "aa", "bb", "cc")
}

func TestAnalyze_ReadsTheIR(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		units []irUnit
		want  int
	}{
		{"three packages with one fingerprint", threeOf(language.Go, "format", ".go"), 3},
		{"a python copy is a finding too", threeOf(language.Python, "format", ".py"), 3},
		{
			"languages are never compared with each other",
			slices.Concat(
				copiesOf(language.Go, "format", ".go", 5, "aa"),
				copiesOf(language.Python, "format", ".py", 5, "bb"),
			),
			0,
		},
		{
			"statements are off by default",
			copiesOf(language.Go, "format", ".go", 3, "aa", "bb", "cc"),
			3,
		},
		{"skipped name", threeOf(language.Go, "String", ".go"), 0},
		{"parse error drops the file", append(
			copiesOf(language.Go, "format", ".go", 5, "aa"),
			irUnit{
				path: "cc/cc.go", name: "format", hash: "h-format", lang: language.Go,
				statements: 5, parseError: "broken",
			},
		), 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := irRows(irContext(testCase.units)); len(got) != testCase.want {
				t.Fatalf("rows = %q, want %d", got, testCase.want)
			}
		})
	}
}

func TestCollect_SortsSitesOnce(t *testing.T) {
	t.Parallel()

	names := []string{"aa/a.go", "aa/a.go.go", "bb/b.go"}
	units := make([]irUnit, 0, len(names))
	for _, name := range names {
		units = append(units, irUnit{
			path: name, name: "format", hash: "h-format", lang: language.Go, statements: 5,
		})
	}
	groups := collect(irContext(units), settings{minPackages: 2})
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	got := make([]string, 0, len(groups[0].sites))
	for _, found := range groups[0].sites {
		got = append(got, fmt.Sprintf("%s:%d", found.file, found.line))
	}
	if want := []string{"aa/a.go.go:7", "aa/a.go:7", "bb/b.go:7"}; !slices.Equal(got, want) {
		t.Fatalf("sites = %q, want %q", got, want)
	}
}

type expiredProvider struct{}

func (expiredProvider) Languages() []language.ID { return []language.ID{language.Dart} }

func (expiredProvider) Summarize(
	ctx context.Context, _ syntax.Corpus,
) (map[string]*syntax.File, error) {
	return nil, ctx.Err()
}

func TestAnalyze_ReportsAPartialScan(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		limit    time.Duration
		origin   pass.Origin
		wantRows int
	}{
		{"budget held", time.Hour, pass.OriginCLI, 3},
		{"budget expired", -time.Second, pass.OriginCLI, 4},
		{"budget expired in a hook stays silent", -time.Second, pass.OriginHook, 3},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := irContext(threeOf(language.Go, "format", ".go"))
			ctx.Origin = testCase.origin
			repo := ctx.RepoSyntax()
			ctx.RepoSyntax = func() *syntax.Cache {
				return syntax.Join(repo, syntax.NewBoundedCache(
					[]syntax.Provider{expiredProvider{}},
					syntax.Corpus{
						Sources: []syntax.Source{{Path: "lib/a.dart"}},
						Read: func(string) ([]byte, bool) {
							return []byte("x"), true
						},
					},
					testCase.limit,
				))
			}
			rows := irRows(ctx)
			if len(rows) != testCase.wantRows {
				t.Fatalf("rows = %q, want %d", rows, testCase.wantRows)
			}
			if testCase.wantRows == 4 && !strings.Contains(rows[0], "clone check was partial") {
				t.Fatalf("first row = %q, want the partial notice", rows[0])
			}
			if found := NewAnalyzer().Analyze(ctx); testCase.wantRows == 4 &&
				found[0].Severity != finding.SeverityInfo {
				t.Fatalf("notice severity = %q, want info", found[0].Severity)
			}
		})
	}
}
